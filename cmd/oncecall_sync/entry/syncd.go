package entry

import (
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/entry/syncd"
	"oncecall/cmd/oncecall_sync/entry/syncd/scheduler"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/log"
	"oncecall/cmd/oncecall_sync/global/metric"
	"oncecall/cmd/oncecall_sync/plan/v1"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/connpool"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/msg"
	"sync"
	"time"

	"oncecall/utils/generic"
)

type syncdPlanData struct {
	hash int64
	p    plan.Plan
	ps   *plan.PlanState
}
type SyncdEntryGlobal struct {
	sharedGroup state.SharedGroupCtl
	fetcher     syncd.DbFetcher
	proc        syncd.ProcSync
	syncOnce    sync.Once

	self               types.ConnPoolCloser
	loadManageDataTime time.Time
	scheduler          *scheduler.PlanScheduler
}

func syncdPurgeConnAndGroup(list []vo.SyncdConnInfo, g *SyncdEntryGlobal) {
	aliveGroup := g.sharedGroup.Groups()

	currentGroup := make([]string, 0, 10)
	currentIdent := make(map[string][]string, 10)

	for _, conn := range list {
		currentGroup = generic.FixAppend(currentGroup, conn.Group, 10)
		if _, exists := currentIdent[conn.Ident]; !exists {
			currentIdent[conn.Ident] = make([]string, 0, 10)
		}
		currentIdent[conn.Ident] = generic.FixAppend(currentIdent[conn.Ident], conn.Ident, 10)
	}

	deleteGroup := generic.Difference(currentGroup, aliveGroup)

	for _, delG := range deleteGroup {
		g.sharedGroup.Delete(delG)
	}

	for _, curG := range currentGroup {
		if !g.sharedGroup.Exists(curG) {
			continue
		}

		purgeG := g.sharedGroup.Get(curG)
		existC, existGetErr := purgeG.GetConnIdentList()
		if existGetErr != nil {

		}
		deleteIdent := generic.Difference(currentIdent[curG], existC)
		for _, delConn := range deleteIdent {
			purgeG.PopConnPool(delConn)
		}
	}
}
func syncdResetConnList(ctx *appctx.CustomContext, g *SyncdEntryGlobal) {
	fetcher := g.fetcher

	list, connListErr := fetcher.ConnList(ctx)
	if connListErr != nil {
		ctx.InsertMsg(connListErr, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code:   msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt: "ConnList Fetch Failed",
		})
		return
	}

	syncdPurgeConnAndGroup(list, g)

	errIdent := make([]string, 0, 10)

	for _, conn := range list {
		if !g.sharedGroup.Exists(conn.Group) {
			g.sharedGroup.Create(conn.Group)
		}

		createG := g.sharedGroup.Get(conn.Group)
		err := createG.PushConnPool(conn.Ident, conn.Info, metric.PoolMetric, log.Log.Gen, log.Log.Gen, log.Log.Conn, metric.PoolCmdMetric)
		if err != nil {
			errIdent = append(errIdent, conn.Ident)
			log.Log.Misc.Error(err.Error())
		}
	}

	if len(errIdent) > 0 {
		ctx.InsertMsg(nil, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code:   msg.SYNC___SYNCD_LOAD_FAILED_NEW_CONN,
		}, appctx.CustomContextLogFormat{
			Fmt:  "Conn Create Failed, list[%v]",
			Args: []any{errIdent},
		})
	}
}

func syncdResetPlan(ctx *appctx.CustomContext, g *SyncdEntryGlobal) {
	planList, fetchErr := g.fetcher.Plan(ctx)
	if fetchErr != nil {
		ctx.InsertMsg(fetchErr, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code:   msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt: "PlanList Fetch Failed",
		})
		return
	}

	if err := g.scheduler.DisPatch(planList); err != nil {
		ctx.InsertMsg(err, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code:   msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt: "PlanList Fetch Failed",
		})
	}
}

func syncdCreateSelfConn(ctx *appctx.CustomContext, conf types.ConnConfig) (types.ConnPoolCloser, error) {
	selfConn, selfConnErr := connpool.NewConnPool(ctx, config.SyncIdent, conf, metric.PoolMetric, log.Log.Gen, log.Log.Gen, log.Log.Conn, metric.PoolCmdMetric)
	if selfConnErr != nil {
		return nil, errgen.ErrG.NewError(selfConnErr, "create failed self conn")
	}
	return selfConn, nil
}

func syncdChkMasterProcAlive(ctx *appctx.CustomContext, g *SyncdEntryGlobal) {
	if g.proc.IsParentRunning() {
		ctx.InsertMsg(nil, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code:   msg.SYNC___SYNCD_MASTER_PROCESS_DOWN,
		}, appctx.CustomContextLogFormat{
			Fmt:  "system = %s",
			Args: []any{config.SyncSystem},
		})
	}
}

func SyncdEntry(ctx *appctx.CustomContext, g *SyncdEntryGlobal) {
	var initErr error = nil

	g.syncOnce.Do(func() {
		selfConnInfo, selfErr := g.fetcher.Self(ctx)
		if selfErr != nil {
			initErr = errgen.ErrG.NewCriticalError(selfErr, "self conn get info failed")
			return
		}

		selfConn, selfConnErr := syncdCreateSelfConn(ctx, selfConnInfo.Info)
		if selfConnErr != nil {
			initErr = errgen.ErrG.NewCriticalError(selfConnErr, "create self conn failed")
			return
		}
		g.self = selfConn
		g.sharedGroup = state.NewGroupSharedState(ctx)
		g.fetcher = syncd.NewDbFetcher()
		g.proc = syncd.NewProcSync()
		g.scheduler = scheduler.NewPlanScheduler(g.sharedGroup, log.Log.Plan, metric.PlanMetric)
	})

	if initErr != nil {
		ctx.InsertMsg(initErr, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code:   msg.SYNC___SYNCD_SELFCONN_LOAD_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt:  "group = %s, ident = %s",
			Args: []any{config.SyncGroup, config.SyncIdent},
		})
		return
	}

	now := time.Now()

	if now.Sub(g.loadManageDataTime).Seconds() > 60 {
		syncdChkMasterProcAlive(ctx, g)
		if ctx.IsErr() {
			return
		}

		syncdResetConnList(ctx, g)
		if ctx.IsErr() {
			return
		}
	}

}
