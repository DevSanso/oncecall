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
}

type SharedStateManageCtl interface {
	SharedStateCommonCtl
	PushConnPool(
		ident string,
		config types.ConnConfig,
		met metric.MetricExtension,
		poolLog, genLog,
		connLog log.LoggerLogExtension[any]) error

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
type ThreadState int

type implSharedState struct {
	ctx    context.Context
	cancel context.CancelFunc

	connPool *generic.SyncMap[string, types.ConnPoolCloser]
}

func NewSharedState(ctx context.Context) SharedState {
	sctx, cancel := context.WithCancel(ctx)

	return &implSharedState{
		sctx,
		cancel,
		generic.NewGenericSyncMap[string, types.ConnPoolCloser](),
	}
}

func (i *implSharedState) ExistsConnPool(ident string) (is bool) {
	if err := i.checkDone(); err != nil {
		return false
	}

	_, exists := i.connPool.Load(ident)
	return exists
}

func (i *implSharedState) GetConnPool(ident string) (connPool types.ConnPool, err error) {
	if err := i.checkDone(); err != nil {
		return nil, errgen.ErrG.NewError(err, "already closed")
	}

	conn, exists := i.connPool.Load(ident)
	if !exists {
		return nil, errgen.ErrG.NewError(nil, "%s not exists", ident)
	}

	return conn, nil
}

func (i *implSharedState) GetContext() context.Context {
	return i.ctx
}

func (i *implSharedState) GetVm(lang string) (vm.Vm, error) {
	if err := i.checkDone(); err != nil {
		return nil, errgen.ErrG.NewError(err, "already closed")
	}
	return lua.NewLuaVM(), nil
}

func (i *implSharedState) PopConnPool(ident string) {
	if err := i.checkDone(); err != nil {
		return
	}
	data, exists := i.connPool.LoadAndDelete(ident)
	if exists {
		_ = data.Close()
	}
}

func (i *implSharedState) checkDone() error {
	var ret error = nil
	select {
	case <-i.ctx.Done():
		ret = errgen.ErrG.NewError(nil, "shared context is done")
	default:
	}
	return ret
}

func (i *implSharedState) PushConnPool(
	ident string,
	config types.ConnConfig,
	met metric.MetricExtension,
	poolLog, genLog, connLog log.LoggerLogExtension[any]) error {

	if err := i.checkDone(); err != nil {
		return errgen.ErrG.NewError(err, "push failed")
	}

	if p, exists := i.connPool.Load(ident); exists {
		_ = p.Close()
		i.connPool.Delete(ident)
	}
	p, connErr := connpool.NewConnPool(i.ctx, ident, config, met, poolLog, genLog, connLog)
	if connErr != nil {
		return errgen.ErrG.NewError(connErr, "")
	}
	i.connPool.Store(ident, p)
	return nil
}

func (i *implSharedState) Close() error {
	if err := i.checkDone(); err != nil {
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
