package entry

import (
	"context"
	"maps"
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/entry/syncd"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/log"
	"oncecall/cmd/oncecall_sync/global/metric"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/connpool"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/msg"
	"sync"

	"oncecall/utils"
	"oncecall/utils/generic"
	"slices"
	"time"
)

func syncdResetDbList(s state.SharedState, fetcher syncd.DbFetcher) error {
	list, listErr := fetcher.DBList(s.GetContext())
	if listErr != nil {
		return errgen.ErrG.NewError(listErr, "get failed db list")
	}

	for ident, info := range list {
		p, pErr := s.GetConnPool(ident)
		if pErr != nil {
			return errgen.ErrG.NewError(pErr, "get failed conn pool")
		}

		cmp := p.GetConfig()
		if cmp.Server == info.Server && cmp.Name == info.Name {
			continue
		}
		newP, newErr := connpool.NewConnPool(s.GetContext(), ident, info, metric.Metric, log.Log.Gen, log.Log.Gen, log.Log.Conn)
		if newErr != nil {
			return errgen.ErrG.NewError(newErr, "new conn pool failed")
		}
		s.PushConnPool(ident, newP)
	}

	return nil
}

func syncdResetScriptPlan(s state.SharedState, private *syncd.PrivateState, ks []string, scriptList map[string]generic.Pair[[16]byte, cfg.PlanConfig]) {
	/**private.PlanMap.Range(func(key string, _ syncd.PlanData) bool {
		if !slices.Contains(ks, key) {
			private.PlanMap.Delete(key)
		}
		return true
	})

	for _, k := range ks {
		data := scriptList[k]
		if already, is := private.PlanMap.Load(k); is {
			if slices.Compare(already.Hash[:], data.First[:]) == 0 {
				continue
			}

			_ = already.Plan.Close()
			private.PlanMap.Delete(k)
		}

		sPlan := plan.NewScriptPlan(data.Second, s)
		pState := plan.NewPlanState(s.GetContext(), state.NewIdentKey(config.SyncIdent, k),
			len(data.Second.Plans.Read), data.Second.Option.PlanColsBufAlloc, data.Second.Option.PlanRowBufCap, data.Second.Option.PlanRowBufIdleTime)

		private.PlanMap.Store(k, syncd.PlanData{
			Hash:  data.First,
			Plan:  sPlan,
			State: pState,
		})
	}*/
}

func syncdResetScript(s state.SharedState, private *syncd.PrivateState, fetcher syncd.DbFetcher) error {
	scriptList, listErr := fetcher.Script(s.GetContext())
	if listErr != nil {
		return errgen.ErrG.NewError(listErr, "get failed script list")
	}

	var ks []string = slices.Collect(maps.Keys(scriptList))
	syncdResetScriptPlan(s, private, ks, scriptList)
	return nil
}

func syncdBackground(self types.ConnPool, shared state.SharedStateManageCtl, private *syncd.PrivateState) {
	/**for {
		select {
		case <-shared.GetContext().Done():
			return
		default:
		}

		private.PlanMap.Range(func(key string, v syncd.PlanData) bool {
			ik := state.NewIdentKey(config.SyncIdent, key)
			isRun, exists := shared.GetThreadState(ik)
			if exists && isRun {
				return true
			}

			go func() {
				shared.SetRunningThreadState(ik)
				err := v.Plan.Run(&v.State, true)
				if err != nil {
					frame := errlist.ErrG.NewError(err, "plan failed")
					log.Log.Proc.Error("%s", frame)
				}
				shared.SetStopThreadState(ik)
			}()

			return true
		})

		utils.IntervalSleep(time.Second, time.Millisecond*10)
	}*/
}

var (
	gSyncShared state.SharedState
	gSyncPrivate *syncd.PrivateState
	gSyncFetcher syncd.DbFetcher
	gSyncProc syncd.ProcSync
	gInitSyncOnce sync.Once
)

type SyncdEntryGlobal struct {
	shared state.SharedState
	private *syncd.PrivateState
	fetcher syncd.DbFetcher
	proc syncd.ProcSync
	syncOnce sync.Once

	self types.ConnPoolCloser
}

func SyncdEntry(ctx *appctx.CustomContext, g *SyncdEntryGlobal) {
	gInitSyncOnce.Do(func() {
		gSyncShared = state.NewSharedState(ctx)
		gSyncPrivate = syncd.NewPrivateState(ctx, metric.Metric, log.Log.Proc)
		gSyncFetcher = syncd.NewDbFetcher()
		gSyncProc =  syncd.ProcSync{}
	})
	
	selfConnInfo := gSyncFetcher.Self(gSyncShared.GetContext())
	if ctx.IsErr() {return}

	selfConn, selfConnErr := connpool.NewConnPool(ctx, config.SyncIdent, selfConnInfo, metric.Metric, log.Log.Gen, log.Log.Gen, log.Log.Conn)
	if selfConnErr != nil {
		ctx.InsertMsg(selfConnErr, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_GET_FAILED_SELF_POOL,
		}, appctx.CustomContextLogFormat{
			Fmt:"system = %s , ident = %s"
			Args: []any{config.SyncSystem, config.SyncIdent},
		})
		return
	}

	selfConnInfo := gSyncFetcher.DBList(gSyncShared.GetContext())
	if ctx.IsErr() {return}
}
