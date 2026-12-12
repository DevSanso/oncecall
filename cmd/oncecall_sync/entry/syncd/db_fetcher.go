package syncd

import (
	"context"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"reflect"
)

type DbFetcher interface {
	Self(ctx context.Context) (vo.SyncdConnInfo, error)
	ConnList(ctx context.Context) ([]vo.SyncdConnInfo, error)
	Plan(ctx context.Context) ([]vo.SyncdPlanData, error)
}

type implDbFetcher struct{}

func NewDbFetcher() DbFetcher {
	return &implDbFetcher{}
}

func (i implDbFetcher) parsingConnInfo(data [][]any, idx int, output *vo.SyncdConnInfo) error {
	var convOk bool = false

	output.Group, convOk = data[idx][0].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db dbtype row content not matching %s", reflect.ValueOf(data[idx][0]).Type().Name())
	}

	output.Ident, convOk = data[idx][1].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db dbtype row content not matching %s", reflect.ValueOf(data[idx][0]).Type().Name())
	}

	output.Info.DBType, convOk = data[idx][2].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db dbtype row content not matching %s", reflect.ValueOf(data[idx][1]).Type().Name())
	}

	output.Info.Server, convOk = data[idx][3].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db server address row content not matching %s", reflect.ValueOf(data[idx][2]).Type().Name())
	}

	output.Info.Name, convOk = data[idx][4].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db dbname row content not matching %s", reflect.ValueOf(data[idx][3]).Type().Name())
	}

	output.Info.Id, convOk = data[idx][5].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db userid row content not matching %s", reflect.ValueOf(data[idx][4]).Type().Name())
	}

	output.Info.Password, convOk = data[idx][6].(string)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db password row content not matching %s", reflect.ValueOf(data[idx][5]).Type().Name())
	}

	var maxConn int32
	maxConn, convOk = data[idx][7].(int32)
	if !convOk {
		return errgen.ErrG.NewError(nil, "db maxconn row content not matching %s", reflect.ValueOf(data[idx][6]).Type().Name())
	}
	output.Info.MaxConn = int(maxConn)
	return nil
}

func (i implDbFetcher) dbOption(ctx context.Context, system string, group string, ident string) (map[string]any, error) {

	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.DbOption,
		Args:          []any{system, group, ident},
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

func (i implDbFetcher) Self(ctx context.Context) (vo.SyncdConnInfo, error) {
	var ret vo.SyncdConnInfo

	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.SelfConnInfo,
		Args:          []any{config.SyncSystem, config.SyncGroup, config.SyncIdent},
		IsTransaction: false,
	})

	if err != nil {
		return ret, errgen.ErrG.NewError(err, "SELF: db list ident failed : %s", config.Config.Cmd.Db.Query.Sync.SelfConnInfo)
	}

	if len(data) != 1 {
		return ret, errgen.ErrG.NewError(nil, "SELF: not unique data, group=%s ident=%s", config.SyncGroup, config.SyncIdent)
	}

	if err := i.parsingConnInfo(data, 0, &ret); err != nil {
		return ret, errgen.ErrG.NewError(err,  "SELF: failed data[all:%d, current:%d]",len(data), 0)
	}

	if ret.Ident != config.SyncIdent {
		return ret,  errgen.ErrG.NewError(nil,  "SELF: ident, %s != %s ",ret.Ident, config.SyncIdent)
	}

	if ret.Group != config.SyncGroup {
		return ret,  errgen.ErrG.NewError(nil,  "SELF: group, %s != %s ",ret.Group, config.SyncGroup)
	}

	opt, optErr := i.dbOption(ctx, config.SyncSystem, config.SyncGroup, config.SyncIdent)
	if optErr != nil {
		return ret,  errgen.ErrG.NewError(optErr,  "SELF: get failed option")
	}
	ret.Info.OptionMap = opt

	return ret, nil
}
func (i implDbFetcher) ConnList(ctx context.Context) ([]vo.SyncdConnInfo, error) {
	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.ConnList,
		Args:          []any{config.SyncSystem},
		IsTransaction: false,
	})

	if err != nil {
		return nil,  errgen.ErrG.NewError(err,   "ConnList: db list ident failed : %s", config.Config.Cmd.Db.Query.Sync.ConnList)
	}

	if len(data) == 0 {
		return nil, nil
	}
	ret := make([]vo.SyncdConnInfo, 0, len(data))

	for idx := range data {
		if len(data[idx]) != 1 {
			return nil, errgen.ErrG.NewError(nil, "ConnList: db ident row length not matching %d", len(data[idx]))
		}

		var info vo.SyncdConnInfo

		if err := i.parsingConnInfo(data, idx, &info); err != nil {
			return nil, errgen.ErrG.NewError(err,  "ConnList: failed data[all:%d, current:%d]", len(data), idx)
		}
		opt, optErr := i.dbOption(ctx, config.SyncSystem, info.Group, info.Ident)
		if optErr != nil {
			return nil, errgen.ErrG.NewError(optErr,  "ConnList: get failed option")
		}
		info.Info.OptionMap = opt
		ret = append(ret, info)
	}

	return ret, nil
}

func (i implDbFetcher) Plan(ctx context.Context) ([]vo.SyncdPlanData, error) {
	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Sync.Script,
		Args:          []any{config.SyncSystem},
		IsTransaction: false,
	})

	if err != nil {
		return nil, errgen.ErrG.NewError(err,   "SCRIPT: script ident failed : %s", config.Config.Cmd.Db.Query.Sync.Script)
	}

	if len(data) == 0 {
		return nil, nil
	}

	ret := make([]vo.SyncdPlanData, len(data))

	for idx := range data {
		if len(data[idx]) != 4 {
			return nil, errgen.ErrG.NewError(nil,   "SCRIPT: db script row length not matching %v", data[idx])
		}

		var planHash int64
		var planName string
		var planData string
		var planType string
		var convOk bool

		planHash, convOk = data[idx][0].(int64)
		if !convOk {
			return nil, errgen.ErrG.NewError(nil,   "SCRIPT: db hash row content not matching %s",reflect.ValueOf(data[idx][0]).Type().Name())
		}

		planName, convOk = data[idx][1].(string)
		if !convOk {
			return nil, errgen.ErrG.NewError(nil,   "SCRIPT: db name row content not matching %s",reflect.ValueOf(data[idx][1]).Type().Name())
		}

		planData, convOk = data[idx][2].(string)
		if !convOk {
			return nil,  errgen.ErrG.NewError(nil, "SCRIPT: db data row content not matching %s",reflect.ValueOf(data[idx][2]).Type().Name())
		}

		planType, convOk = data[idx][3].(string)
		if !convOk {
			return nil,  errgen.ErrG.NewError(nil, "SCRIPT: db data row content not matching %s",reflect.ValueOf(data[idx][3]).Type().Name())
		}

		ret[idx] = vo.SyncdPlanData{
			Hash: planHash,
			Name: planName,
			Data: planData,
			Type :planType,
		}
	}

	return ret, nil
}
