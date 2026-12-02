package entry

import (
	"context"
	"oncecall/appctx"
	log "oncecall/cmd/oncecall_sync/global/log"
	"oncecall/msg"
	"oncecall/utils"
	"time"
)

type EntryFn[G any] func(ctx *appctx.CustomContext, g *G)

func EntryLoop[G any](base context.Context, fn EntryFn[G], intervalSec int) {
	isRunning := true
	sec := time.Duration(intervalSec) * time.Second
	appCtx := appctx.WithStdContext(base)

	log.Log.Proc.Debug("Top Entry start")
	var global G
	
	for isRunning {
		select {
			case <- base.Done():
				isRunning = false
			default:
		}
		
		utils.IntervalSleep(sec, time.Millisecond*10)
		fn(appCtx, &global)

		if err := appCtx.Err(); err != nil {

			switch appCtx.Level() {
			case msg.W:
				log.Log.Proc.Warn("%s", err.Error())
			case msg.C:
				log.Log.Proc.Error("%s", err.Error())
				isRunning = false
			case msg.E:
				log.Log.Proc.Warn("%s", err.Error())
			default:
				dummyCtx := appctx.WithStdContext(base)
				dummyCtx.InsertMsg(nil, appctx.CustomContextMsg{
					Code:   msg.COMMON___INVALIDED_SWITCH_COND,
					Target: msg.COMMON_TAGET,
				}, appctx.CustomContextLogFormat{
					Fmt: "origin:%s, invalided:%s", Args: []any{err.Error(), appCtx.Level()},
				})

				log.Log.Proc.Error("%s", dummyCtx.Err().Error())
				isRunning = false
			}
		}
	}
	log.Log.Proc.Debug("Top Entry done")
}
