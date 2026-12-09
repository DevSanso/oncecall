package entry

import (
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/entry/master"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/global/log"
	"oncecall/msg"
	"oncecall/utils/generic"
	"sync"
)

func masterCurrentProcList(m master.ProcManager, list []vo.SyncdIdent) (alive []vo.SyncdIdent, down []vo.SyncdIdent) {
	alive = make([]vo.SyncdIdent, 0, len(list))
	down = make([]vo.SyncdIdent, 0, len(list))

	for _, s := range list {
		if m.Alive(s.Group, s.Ident) {
			alive = append(alive, s)
		} else {
			down = append(down, s)
		}
	}

	return
}

func masterReStartDownProc(ctx *appctx.CustomContext, m master.ProcManager, down []vo.SyncdIdent) {
	for _, l := range down {
		pid, err := m.Start(l.Group, l.Ident)

		if err != nil {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Code:   msg.SYNC___MASTER_SYNC_PROCESS_START_FAILED,
				Target: msg.SYNC_TAGET,
			}, appctx.CustomContextLogFormat{
				Fmt:  "failed run proc, syncIdent:%s",
				Args: []any{l},
			})
			return
		}

		log.Log.Entry.Info("start (ident:%s, pid:%d) success", l, pid)
	}
}

func masterDownAliveProc(ctx *appctx.CustomContext, m master.ProcManager, killList []vo.SyncdIdent) {
	for _, l := range killList {
		if err := m.Kill(l.Group, l.Ident); err != nil {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Code:   msg.SYNC___MASTER_SYNC_ROCESS_KILL_FAILED,
				Target: msg.SYNC_TAGET,
			}, appctx.CustomContextLogFormat{
				Fmt:  "failed kill proc, syncIdent:%s",
				Args: []any{l},
			})
			return
		}
	}
}

type MasterEntryGlobal struct {
	procMasterManager master.ProcManager
	dbMasterFetcher   master.DbFetcher
	initMasterOnce    sync.Once
}

func MasterEntry(ctx *appctx.CustomContext, g *MasterEntryGlobal) {
	g.initMasterOnce.Do(func() {
		g.procMasterManager = master.NewProcManager()
		g.dbMasterFetcher = master.NewDbFetcher()
	})

	list := g.dbMasterFetcher.ListSyncdIdent(ctx)
	if ctx.IsErr() {
		return
	}

	alive, down := masterCurrentProcList(g.procMasterManager, list)
	killList := generic.Difference(alive, g.procMasterManager.List())

	masterReStartDownProc(ctx, g.procMasterManager, down)
	if ctx.IsErr() {
		return
	}

	masterDownAliveProc(ctx, g.procMasterManager, killList)
	if ctx.IsErr() {
		return
	}
}
