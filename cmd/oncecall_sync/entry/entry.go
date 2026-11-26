package entry

import (
	"context"
	"oncecall/appctx"
	log "oncecall/cmd/oncecall_sync/global/log"
	"oncecall/msg"
	"oncecall/utils"
	"time"
)

type EntryFn func(ctx *appctx.CustomContext)

func Entry(base context.Context, fn EntryFn, intervalSec int) {
	isRunning := true
	sec := time.Duration(intervalSec) * time.Second
	appCtx := appctx.WithStdContext(base)

	log.Log.Proc.Debug("Top Entry start")
	for isRunning {
		utils.IntervalSleep(sec, time.Millisecond*10)
		fn(appCtx)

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
