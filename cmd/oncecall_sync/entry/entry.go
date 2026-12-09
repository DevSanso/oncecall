package entry

import (
	"context"
	"errors"
	"oncecall/appctx"
	log "oncecall/cmd/oncecall_sync/global/log"
	"oncecall/errgen"
	"oncecall/msg"
	"oncecall/utils"
	"time"
)

type EntryFn[G any] func(ctx *appctx.CustomContext, g *G)

func EntryLoop[G any](base context.Context, fn EntryFn[G], intervalSec int) {
	isRunning := true
	sec := time.Duration(intervalSec) * time.Second
	appCtx := appctx.WithStdContext(base)

	log.Log.Entry.Debug("Top Entry start")
	var global G

	for isRunning {
		select {
		case <-base.Done():
			isRunning = false
		default:
		}

		utils.IntervalSleep(sec, time.Millisecond*10)
		fn(appCtx, &global)

		if err := appCtx.Err(); err != nil {
			switch appCtx.Level() {
			case msg.W:
				log.Log.Entry.Warn("%s", err.Error())
			case msg.C:
				log.Log.Entry.Error("%s", err.Error())
				isRunning = false
			case msg.E:
				log.Log.Entry.Error("%s", err.Error())
			default:
				dummyCtx := appctx.WithStdContext(base)
				dummyCtx.InsertMsg(nil, appctx.CustomContextMsg{
					Code:   msg.COMMON___INVALIDED_SWITCH_COND,
					Target: msg.COMMON_TAGET,
				}, appctx.CustomContextLogFormat{
					Fmt: "origin:%s, invalided:%s", Args: []any{err.Error(), appCtx.Level()},
				})

				log.Log.Entry.Error("%s", dummyCtx.Err().Error())
				isRunning = false
			}

			var castErr *errgen.FnPcError
			errors.As(err, &castErr)

			if castErr != nil && castErr.IsCritical() {
				dummyCtx := appctx.WithStdContext(base)
				dummyCtx.InsertMsg(castErr, appctx.CustomContextMsg{
					Code:   msg.COMMON___CATCH_FNERR_CRITICAL,
					Target: msg.COMMON_TAGET,
				}, appctx.CustomContextLogFormat{
					Fmt: "catch critical error",
				})

				log.Log.Entry.Error("%s", dummyCtx.Err().Error())
				isRunning = false
			}
		}
	}
	log.Log.Entry.Debug("Top Entry done")
}
