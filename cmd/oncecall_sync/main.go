package main

import (
	"context"
	_ "net/http/pprof"
	"oncecall/cmd/oncecall_sync/entry"
	"oncecall/cmd/oncecall_sync/global"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/log"
	logExt "oncecall/extension/log"
	"oncecall/utils/generic"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mainConsoleLogger := logExt.ZapSugaredConsoleLoggerExtension{}
	defer mainConsoleLogger.Close()

	mainConsoleLogger.Info("start: process")
	log.Log.Process.Info("start: process")
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGSEGV, syscall.SIGABRT)

	procCtx, cancel := context.WithCancel(context.Background())

	if config.SyncIdent == "" {
		mainConsoleLogger.Info("start: master process")
		go func() {
			entry.EntryLoop(procCtx, entry.MasterEntry, 1)
			cancel()
		}()
	} else {
		mainConsoleLogger.Info("start: syncd process")
		go func() {
			entry.EntryLoop(procCtx, entry.SyncdEntry, 60)
			cancel()
		}()
	}

loop:
	for {
		select {
		case sig := <-sigs:
			mainConsoleLogger.Info("signal: ", sig)
			log.Log.Process.Info("signal: ", sig)

			if generic.HasIntersection([]os.Signal{syscall.SIGABRT, syscall.SIGSEGV}, []os.Signal{sig}) {
				mainConsoleLogger.Error("error signal: ", sig)
				log.Log.Process.Error("error signal: ", sig)
			}

			break loop
		case <-procCtx.Done():
			mainConsoleLogger.Info("process entry terminated")
			log.Log.Process.Info("process entry terminated")
			break loop
		default:
			time.Sleep(1 * time.Second)
		}
	}

	mainConsoleLogger.Info("Stop: process")
	log.Log.Process.Info("Stop: process")
	cancel()
	global.GlobalClose()
}
