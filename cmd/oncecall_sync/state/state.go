package state

import (
	"context"
	"oncecall/appctx"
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
	GetContext() *appctx.CustomContext
	GetConnPool(ident string) (connPool types.ConnPool, err error)
}

type SharedStateManageCtl interface {
	SharedStateCommonCtl
	PushConnPool(ctx context.Context,
		ident string,
		config types.ConnConfig,
		met metric.MetricExtension,
		poolLog, genLog,
		connLog log.LoggerLogExtension[any]) (error)
	
	PopConnPool(ident string)
	ExistsConnPool(ident string) (is bool)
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
	ctx *appctx.CustomContext

	connPool    *generic.SyncMap[string, types.ConnPoolCloser]
	threadState *generic.SyncMap[ThreadKey, ThreadState]
}

func NewSharedState(ctx *appctx.CustomContext) SharedState {
	return &implSharedState{
		ctx,
		generic.NewGenericSyncMap[string, types.ConnPoolCloser](),
		generic.NewGenericSyncMap[ThreadKey, ThreadState](),
	}
}

func (i *implSharedState) ExistsConnPool(ident string) (is bool) {
	_, exists := i.connPool.Load(ident)
	return exists
}

func (i *implSharedState) GetConnPool(ident string) (connPool types.ConnPool, err error) {
	conn, exists := i.connPool.Load(ident)
	if !exists {
		return nil, errgen.ErrG.NewError(nil, "%s not exists", ident)
	}

	return conn, nil
}

func (i *implSharedState) GetContext() *appctx.CustomContext {
	return i.ctx
}

func (i *implSharedState) GetVm(lang string) (vm.Vm, error) {
	return lua.NewLuaVM(), nil
}

func (i *implSharedState) PopConnPool(ident string) {
	data, exists := i.connPool.LoadAndDelete(ident)
	if exists {
		data.Close()
	}
}

func (i *implSharedState)PushConnPool(ctx context.Context,
	ident string,
	config types.ConnConfig,
	met metric.MetricExtension,
	poolLog, genLog, connLog log.LoggerLogExtension[any]) error {
	if p, exists := i.connPool.Load(ident); exists {
		_ = p.Close()
		i.connPool.Delete(ident)
	}
	p, connErr := connpool.NewConnPool(ctx, ident, config, met, poolLog, genLog, connLog)
	if connErr != nil {
		return errgen.ErrG.NewError(connErr, "")
	}
	i.connPool.Store(ident, p)
	return nil
}
