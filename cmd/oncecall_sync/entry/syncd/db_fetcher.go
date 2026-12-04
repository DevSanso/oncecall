package syncd

import (
	"context"
	"crypto/md5"
	"fmt"
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/msg"

	"oncecall/extension/parser"
	"oncecall/utils/generic"
	"reflect"
	"unsafe"
)

type DbFetcher interface {
	Self(ctx *appctx.CustomContext) types.ConnConfig
	DBList(ctx *appctx.CustomContext) map[string]cfg.ConnConfig
	Script(ctx *appctx.CustomContext) (map[string]generic.Pair[[16]byte, cfg.PlanConfig])
}

type implDbFetcher struct{}

func NewDbFetcher() DbFetcher {
	return &implDbFetcher{}
}

func (i implDbFetcher) parsingConnInfo(data [][]any, idx int, outputIdent *string, output *cfg.ConnConfig) error {
	var convOk bool = false

	*outputIdent, convOk = data[idx][0].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db dbtype row content not matching %s", reflect.ValueOf(data[idx][0]).Type().Name())
	}

	output.DBType, convOk = data[idx][1].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db dbtype row content not matching %s", reflect.ValueOf(data[idx][1]).Type().Name())
	}

	output.Server, convOk = data[idx][2].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db server address row content not matching %s", reflect.ValueOf(data[idx][2]).Type().Name())
	}

	output.Name, convOk = data[idx][3].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db dbname row content not matching %s", reflect.ValueOf(data[idx][3]).Type().Name())
	}

	output.Id, convOk = data[idx][4].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db userid row content not matching %s", reflect.ValueOf(data[idx][4]).Type().Name())
	}

	output.Password, convOk = data[idx][5].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db password row content not matching %s", reflect.ValueOf(data[idx][5]).Type().Name())
	}

	output.MaxConn, convOk = data[idx][6].(int)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db maxconn row content not matching %s", reflect.ValueOf(data[idx][6]).Type().Name())
	}
	return nil
}

func (i implDbFetcher) dbOption(ctx context.Context, system string, ident string) (map[string]any, error) {

	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.DbList,
		Args:          []any{system, ident},
		IsTransaction: false,
	})

	if err != nil {
		return nil, errgen.ErrG.NewError(err, "db option ident failed : %s", config.Config.Cmd.Db.Query.Manage.DbSyncList)
	}

	var ret = make(map[string]any, len(data))
	for idx := range data {
		if len(data[idx]) != 2 {
			return nil, errgen.ErrG.NewError(nil, "db script row length not matching %d", len(data[idx]))
		}

		key, convOk := data[idx][0].(string)
		if !convOk {
			return nil, errgen.ErrG.NewError(nil, "db key row content not matching %s", reflect.ValueOf(data[idx][0]).Type().Name())
		}

		ret[key] = data[idx][1]
	}

	return ret, nil
}

func (i implDbFetcher) Self(ctx *appctx.CustomContext) cfg.ConnConfig {
	var ret cfg.ConnConfig

	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.DbList,
		Args:          []any{config.SyncSystem, config.SyncGroup, config.SyncIdent},
		IsTransaction: false,
	})

	if err != nil {
		ctx.InsertMsg(err, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt : "SELF: db list ident failed : %s",
			Args : []any{config.Config.Cmd.Db.Query.Manage.DbSyncList},
		})
		return ret
	}

	if len(data) != 1 {
		ctx.InsertMsg(nil, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt : "SELF: not unique data, group=%s ident=%s",
			Args : []any{config.SyncGroup, config.SyncIdent},
		})
		return ret
	}

	var info cfg.ConnConfig
	var ident string

	if err := i.parsingConnInfo(data, 0, &ident, &info); err != nil {
		ctx.InsertMsg(err, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt : "SELF: failed data[all:%d, current:%d]",
			Args : []any{len(data), 0},
		})
		return ret
	}

	if ident != config.SyncIdent {
		ctx.InsertMsg(nil, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt : "SELF: %s != %s || %s != %s",
			Args : []any{ident, config.SyncIdent},
		})
		return ret
	}

	opt, optErr := i.dbOption(ctx, ident)
	if optErr != nil {
		ctx.InsertMsg(optErr, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt :  "SELF: get failed option",
			Args : nil,
		})
		return ret
	}
	ret.OptionMap = opt

	return ret, nil
}
func (i implDbFetcher) DBList(ctx *appctx.CustomContext) map[string]cfg.ConnConfig {
	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.DbList,
		Args:          []any{config.SyncSystem},
		IsTransaction: false,
	})

	if err != nil {
		ctx.InsertMsg(err, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt : "DBList: db list ident failed : %s",
			Args : []any{config.Config.Cmd.Db.Query.Manage.DbSyncList},
		})
		return nil
	}

	if len(data) == 0 {
		return nil, nil
	}
	ret := make(map[string]types.ConnConfig, len(data))

	for idx := range data {
		if len(data[idx]) != 1 {
			ctx.InsertMsg(nil, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt : "DBLIST: db ident row length not matching %d",
				Args : []any{len(data[idx])},
			})
			return nil
		}

		var info cfg.ConnConfig
		var ident string

		if err := i.parsingConnInfo(data, idx, &ident, &info); err != nil {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt : "DBLIST: failed data[all:%d, current:%d]",
				Args : []any{ len(data), idx},
			})
			return nil
		}
		opt, optErr := i.dbOption(ctx, ident)
		if optErr != nil {
			ctx.InsertMsg(optErr, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt : "DBLIST: get failed option",
				Args : []any{ len(data), idx},
			})
			return nil
		}
		info.OptionMap = opt
		ret[ident] = info
	}

	return ret, nil
}

func (i implDbFetcher) Script(ctx *appctx.CustomContext) (map[string]generic.Pair[[16]byte, cfg.PlanConfig]) {
	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.Script,
		Args:          []any{config.SyncSystem, config.SyncIdent},
		IsTransaction: false,
	})

	if err != nil {
		ctx.InsertMsg(optErr, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt : "SCRIPT: script ident failed : %s",
			Args : []any{ config.Config.Cmd.Db.Query.Manage.DbSyncList},
		})
		return nil
	}

	if len(data) == 0 {
		return nil, nil
	}

	ret := make(map[string]generic.Pair[[16]byte, cfg.PlanConfig], len(data))
	var parser parser.ParserExtension[cfg.PlanConfig] = parser.TomlParserExtension[cfg.PlanConfig]{}

	for idx := range data {
		if len(data[idx]) != 2 {
			ctx.InsertMsg(nil, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt : "SCRIPT: db script row length not matching %d",
				Args : []any{ data[idx]},
			})
			return nil
		}

		var scriptName string
		var scriptData string
		var scriptConfig cfg.PlanConfig
		var convOk bool

		scriptName, convOk = data[idx][0].(string)
		if !convOk {
			ctx.InsertMsg(nil, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt : "SCRIPT: db dbtype row content not matching %s",
				Args : []any{reflect.ValueOf(data[idx][0]).Type().Name()},
			})
			return nil
		}

		scriptData, convOk = data[idx][1].(string)
		if !convOk {
			ctx.InsertMsg(nil, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt : "SCRIPT: db dbtype row content not matching %s",
				Args : []any{ reflect.ValueOf(data[idx][1]).Type().Name()},
			})
			return nil
		}

		if parserErr := parser.Parse(unsafe.Slice(unsafe.StringData(scriptData), len(scriptData)), &scriptConfig); parserErr != nil {
			ctx.InsertMsg(parserErr, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code: msg.SYNC___SYNCD_DBFETCHER_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt : "SCRIPT: db script row content : %s",
				Args : []any{ scriptConfig}
			})
			return nil
		}
		hash := md5.Sum(unsafe.Slice(unsafe.StringData(scriptData), len(scriptData)))
		ret[scriptName] = generic.Pair[[16]byte, cfg.PlanConfig]{First: hash, Second: scriptConfig}
	}

	return ret, nil
}
