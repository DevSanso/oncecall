package global

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	log2 "oncecall/cmd/oncecall_sync/global/log"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/cmd/oncecall_sync/global/metric"
	"oncecall/connpool"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/parser"
	"oncecall/utils"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"time"

	_ "net/http/pprof"
)

var (
	cfgFile    = flag.String("cfgPath", "../cfg/oncecall.query.toml", "config file")
	cpu        = flag.Int("cpu", runtime.NumCPU()/2, "cpu core")
	syncIdent  = flag.String("syncIdent", "", "sync conn ident")
	syncGroup  = flag.String("syncGroup", "", "sync conn group")
	syncSystem = flag.String("syncSystem", "", "syncSystem")
)

var (
	_closer []io.Closer
)

func GlobalClose() {
	for _, closer := range _closer {
		_ = closer.Close()
		fmt.Println("close closer : %s", reflect.TypeOf(closer).Name())
	}
}

func initLogger() {
	if config.Config.Log.Type == "file" && config.Config.Log.File != nil {
		size, sizeParsingErr := utils.ParseMemorySize(config.Config.Log.File.MaxSize)
		if sizeParsingErr != nil {
			panic("Init : " + sizeParsingErr.Error())
		}

		procExec, execErr := os.Executable()
		if execErr != nil {
			panic("Init : " + execErr.Error())
		}

		logBaseName := ""
		systemName := *syncSystem
		identName := "_"
		groupName := "_"

		if syncIdent != nil {
			identName = *syncIdent
		}

		if syncGroup != nil {
			groupName = *syncGroup
		}

		logBaseName = strings.Join([]string{
			filepath.Base(procExec),
			systemName,
			identName,
			groupName,
			strconv.Itoa(os.Getpid()),
		}, ".")

		dir := config.Config.Log.File.Dir
		rotate := config.Config.Log.File.Rotate

		log2.Log.Plan = &log.ZapSugaredFileLoggerExtension{
			Dir:     dir,
			Name:    logBaseName + ".plan",
			Level:   config.Config.Log.Level,
			MaxSize: size,
			BackUp:  rotate,
		}

		log2.Log.Conn = &log.ZapSugaredFileLoggerExtension{
			Dir:     dir,
			Name:    logBaseName + ".conn",
			Level:   config.Config.Log.Level,
			MaxSize: size,
			BackUp:  rotate,
		}

		log2.Log.Entry = &log.ZapSugaredFileLoggerExtension{
			Dir:     dir,
			Name:    logBaseName + ".entry",
			Level:   config.Config.Log.Level,
			MaxSize: size,
			BackUp:  rotate,
		}

		log2.Log.Gen = &log.ZapSugaredFileLoggerExtension{
			Dir:     dir,
			Name:    logBaseName + ".gen",
			Level:   config.Config.Log.Level,
			MaxSize: size,
			BackUp:  rotate,
		}

		log2.Log.Process = &log.ZapSugaredFileLoggerExtension{
			Dir:     dir,
			Name:    logBaseName + ".process",
			Level:   config.Config.Log.Level,
			MaxSize: size,
			BackUp:  rotate,
		}

		log2.Log.Misc = &log.ZapSugaredFileLoggerExtension{
			Dir:     dir,
			Name:    logBaseName + ".misc",
			Level:   config.Config.Log.Level,
			MaxSize: size,
			BackUp:  rotate,
		}

		log2.Log.Metrics = &log.ZapSugaredFileLoggerExtension{
			Dir:     dir,
			Name:    logBaseName + ".metrics",
			Level:   config.Config.Log.Level,
			MaxSize: size,
			BackUp:  rotate,
		}
	} else if config.Config.Log.Type == "conn" && config.Config.Log.Conn != nil {
		connLogger := &log.ConnLoggerExtension{
			ConnFn: func() (types.ConnPoolCloser, error) {
				logConn, logConnErr := connpool.NewConnPool(context.Background(),
					"__oncecall_sync_internal_logger",
					config.Config.Log.Conn.ConnInfo,
					metric.PoolMetric, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, metric.PoolCmdMetric)

				if logConnErr != nil {
					return nil, errgen.ErrG.NewError(logConnErr, "conn pool init failed")
				}
				return logConn, nil
			},
			System:      config.SyncSystem,
			Group:       config.SyncGroup,
			Ident:       config.SyncIdent,
			InsertCmd:   config.Config.Log.Conn.InsertCmd,
			PollingTime: time.Duration(config.Config.Log.Conn.PollingTimeMs) * time.Millisecond,
		}

		log2.Log.Plan = connLogger

		log2.Log.Conn = connLogger

		log2.Log.Entry = connLogger

		log2.Log.Gen = connLogger

		log2.Log.Process = connLogger

		log2.Log.Misc = connLogger

		log2.Log.Metrics = connLogger
	} else {
		log2.Log.Plan = &log.ZapSugaredConsoleLoggerExtension{}

		log2.Log.Conn = &log.ZapSugaredConsoleLoggerExtension{}

		log2.Log.Entry = &log.ZapSugaredConsoleLoggerExtension{}

		log2.Log.Gen = &log.ZapSugaredConsoleLoggerExtension{}

		log2.Log.Process = &log.ZapSugaredConsoleLoggerExtension{}

		log2.Log.Misc = &log.ZapSugaredConsoleLoggerExtension{}

		log2.Log.Metrics = &log.ZapSugaredConsoleLoggerExtension{}
	}

	_closer = append(_closer, log2.Log.Conn)
	_closer = append(_closer, log2.Log.Plan)
	_closer = append(_closer, log2.Log.Gen)
	_closer = append(_closer, log2.Log.Entry)
	_closer = append(_closer, log2.Log.Process)
	_closer = append(_closer, log2.Log.Misc)
	_closer = append(_closer, log2.Log.Metrics)

	log2.Log.Entry.Info("init log success")
	log2.Log.Conn.Info("init log success")
	log2.Log.Plan.Info("init log success")
	log2.Log.Gen.Info("init log success")
	log2.Log.Process.Info("init log success")
	log2.Log.Misc.Info("init log success")
	log2.Log.Metrics.Info("init log success")

}

func init() {
	flag.Parse()
	runtime.GOMAXPROCS(*cpu)

	if *syncSystem == "" {
		panic("Init :syncSystem Is empty")
	}

	configData, configErr := os.ReadFile(*cfgFile)
	if configErr != nil {
		panic("Init :" + configErr.Error())
	}

	var reader parser.ParserExtension[cfg.ProcessConfig] = parser.TomlParserExtension[cfg.ProcessConfig]{}
	if readerErr := reader.Parse(configData, &config.Config); readerErr != nil {
		panic("Init :" + readerErr.Error())
	}

	if config.Config.Perf.Standard != nil {
		go func() {
			if err := http.ListenAndServe(config.Config.Perf.Standard.Address, nil); err != nil {
				panic("Init : " + err.Error())
			}
		}()
	}

	var managePErr error
	manage.ManageP, managePErr = connpool.NewConnPool(
		context.Background(),
		"internalManage",
		config.Config.ManageDB.ConnInfo,
		metric.PoolMetric, log2.Log.Gen, log2.Log.Gen, log2.Log.Conn, metric.PoolCmdMetric)

	if managePErr != nil {
		GlobalClose()
		panic("Init :" + managePErr.Error())
	}

	log2.Log.Entry.Info("init success pool")

	_closer = append(_closer, manage.ManageP)
	timeCtx, canalFn := context.WithTimeout(context.Background(), time.Second*10)

	defer canalFn()
	if managePErr = manage.ManageP.RunExecute(timeCtx, &types.ExecArgs{
		Query:         config.Config.ManageDB.Ping,
		Args:          nil,
		IsTransaction: false,
	}); managePErr != nil {
		log2.Log.Entry.Error("%s", errgen.ErrG.NewError(managePErr, "ping failed (%s)", config.Config.ManageDB.Ping).Error())
		GlobalClose()
		panic("Init :" + managePErr.Error())
	}

	config.SyncIdent = *syncIdent
	config.SyncSystem = *syncSystem
	config.SyncGroup = *syncGroup

	log2.Log.Process.Info("init all success")
}
