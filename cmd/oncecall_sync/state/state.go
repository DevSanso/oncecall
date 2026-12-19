package state

import (
	"context"
	"io"
	"oncecall/connpool"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/metric"

	"oncecall/utils/generic"
	"oncecall/vm"
	"oncecall/vm/lua"
)

type SharedStateCommonCtl interface {
	GetContext() context.Context
	GetConnPool(ident string) (connPool types.ConnPool, err error)
	GetConnPoolList() (connPoolList map[string]types.ConnPool, err error)
	GetConnIdentList() (connIdentList []string, err error)
}

type SharedStateManageCtl interface {
	SharedStateCommonCtl
	PushConnPool(
		ident string,
		config types.ConnConfig,
		met metric.MetricExtension[float64],
		poolLog, genLog,
		connLog log.LoggerLogExtension[any],
		cmdMet metric.MetricExtension[types.CmdMetricData]) error

	PopConnPool(ident string)
	ExistsConnPool(ident string) (is bool)
	io.Closer
}

type SharedStatePlanCtl interface {
	SharedStateCommonCtl
	GetVm(lang string) (vm.Vm, error)
}

type SharedState interface {
	SharedStateManageCtl
	SharedStatePlanCtl
}

type SharedGroupCtlGetter interface {
	Get(group string) SharedState
	Exists(group string) bool
	Groups() []string
	GetContext() context.Context
}

type SharedGroupCtlSetter interface {
	Create(group string) SharedState
	Delete(group string)
	io.Closer
}

type SharedGroupCtl interface {
	SharedGroupCtlGetter
	SharedGroupCtlSetter
}

type implSharedState struct {
	ctx    context.Context
	cancel context.CancelFunc

	connPool *generic.SyncMap[string, types.ConnPoolCloser]
}

func stateCheckDone(ctx context.Context) error {
	var ret error = nil
	select {
	case <-ctx.Done():
		ret = errgen.ErrG.NewError(nil, "shared context is done")
	default:
	}
	return ret
}

func newSharedState(ctx context.Context) SharedState {
	sctx, cancel := context.WithCancel(ctx)

	return &implSharedState{
		sctx,
		cancel,
		generic.NewGenericSyncMap[string, types.ConnPoolCloser](),
	}
}

func (i *implSharedState) GetConnIdentList() (connIdentList []string, err error) {
	if err := stateCheckDone(i.ctx); err != nil {
		return nil, errgen.ErrG.NewError(err, "already closed")
	}
	buf := make([]string, 0, 10)
	i.connPool.Range(func(key string, value types.ConnPoolCloser) bool {
		buf = generic.FixAppend(buf, key, 10)
		return true
	})

	return buf, nil
}

func (i *implSharedState) ExistsConnPool(ident string) (is bool) {
	if err := stateCheckDone(i.ctx); err != nil {
		return false
	}

	_, exists := i.connPool.Load(ident)
	return exists
}

func (i *implSharedState) GetConnPool(ident string) (connPool types.ConnPool, err error) {
	if err := stateCheckDone(i.ctx); err != nil {
		return nil, errgen.ErrG.NewError(err, "already closed")
	}

	conn, exists := i.connPool.Load(ident)
	if !exists {
		return nil, errgen.ErrG.NewError(nil, "%s not exists", ident)
	}

	return conn, nil
}

func (i *implSharedState) GetConnPoolList() (connPoolList map[string]types.ConnPool, err error) {
	if err := stateCheckDone(i.ctx); err != nil {
		return nil, errgen.ErrG.NewError(err, "already closed")
	}
	capture := make(map[string]types.ConnPool, 10)
	i.connPool.Range(func(key string, value types.ConnPoolCloser) bool {
		capture[key] = value
		return true
	})

	return capture, nil
}

func (i *implSharedState) GetContext() context.Context {
	return i.ctx
}

func (i *implSharedState) GetVm(lang string) (vm.Vm, error) {
	if err := stateCheckDone(i.ctx); err != nil {
		return nil, errgen.ErrG.NewError(err, "already closed")
	}
	return lua.NewLuaVM(), nil
}

func (i *implSharedState) PopConnPool(ident string) {
	if err := stateCheckDone(i.ctx); err != nil {
		return
	}
	data, exists := i.connPool.LoadAndDelete(ident)
	if exists {
		_ = data.Close()
	}
}

func (i *implSharedState) PushConnPool(
	ident string,
	config types.ConnConfig,
	met metric.MetricExtension[float64],
	poolLog, genLog, connLog log.LoggerLogExtension[any], cmdMet metric.MetricExtension[types.CmdMetricData]) error {

	if err := stateCheckDone(i.ctx); err != nil {
		return errgen.ErrG.NewError(err, "push failed")
	}

	if p, exists := i.connPool.Load(ident); exists {
		_ = p.Close()
		i.connPool.Delete(ident)
	}
	p, connErr := connpool.NewConnPool(i.ctx, ident, config, met, poolLog, genLog, connLog, cmdMet)
	if connErr != nil {
		return errgen.ErrG.NewError(connErr, "")
	}
	i.connPool.Store(ident, p)
	return nil
}

func (i *implSharedState) Close() error {
	if err := stateCheckDone(i.ctx); err != nil {
		return errgen.ErrG.NewError(err, "already closed")
	}

	i.cancel()

	i.connPool.Range(func(key string, value types.ConnPoolCloser) bool {
		_ = value.Close()
		i.connPool.Delete(key)
		return true
	})

	return nil
}

type implGroupSharedState struct {
	ctx    context.Context
	cancel context.CancelFunc
	group  *generic.SyncMap[string, SharedState]
}

func NewGroupSharedState(ctx context.Context) SharedGroupCtl {
	sctx, cancel := context.WithCancel(ctx)

	return &implGroupSharedState{
		ctx:    sctx,
		cancel: cancel,
		group:  generic.NewGenericSyncMap[string, SharedState](),
	}
}

func (s *implGroupSharedState) GetContext() context.Context {
	return s.ctx
}

func (s *implGroupSharedState) Create(group string) SharedState {
	if err := stateCheckDone(s.ctx); err != nil {
		return nil
	}

	g, exists := s.group.Load(group)
	if exists {
		_ = g.Close()
		s.group.Delete(group)
	}
	newS := newSharedState(s.ctx)
	s.group.Store(group, newS)
	return newS
}

func (s *implGroupSharedState) Delete(group string) {
	if err := stateCheckDone(s.ctx); err != nil {
		return
	}

	g, exists := s.group.LoadAndDelete(group)
	if exists {
		_ = g.Close()
	}
}

func (s *implGroupSharedState) Get(group string) SharedState {
	if err := stateCheckDone(s.ctx); err != nil {
		return nil
	}

	g, exists := s.group.Load(group)
	if exists {
		return g
	}

	return nil
}

func (s *implGroupSharedState) Exists(group string) bool {
	if err := stateCheckDone(s.ctx); err != nil {
		return false
	}

	_, exists := s.group.Load(group)
	if exists {
		return true
	}

	return false
}

func (s *implGroupSharedState) Groups() []string {
	if err := stateCheckDone(s.ctx); err != nil {
		return nil
	}

	buf := make([]string, 0, 10)
	s.group.Range(func(key string, value SharedState) bool {
		buf = generic.FixAppend(buf, key, 10)
		return true
	})

	return buf
}

func (s *implGroupSharedState) Close() error {
	if err := stateCheckDone(s.ctx); err != nil {
		return errgen.ErrG.NewError(err, "already closed")
	}

	s.cancel()

	s.group.Range(func(key string, value SharedState) bool {
		_ = value.Close()
		s.group.Delete(key)
		return true
	})

	return nil
}
