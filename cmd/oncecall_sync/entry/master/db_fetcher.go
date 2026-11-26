package master

import (
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/connpool/types"
	"oncecall/msg"
)

type DbFetcher interface {
	DBListIdent(ctx *appctx.CustomContext) []string
}

type implDbFetcher struct{}

func NewDbFetcher() DbFetcher {
	return &implDbFetcher{}
}

func (i implDbFetcher) DBListIdent(ctx *appctx.CustomContext) []string {
	data, _, _, err := manage.ManageP.RunQuery(ctx, &types.QueryArgs{
		Query:         config.Config.Cmd.Db.Query.Manage.DbSyncList,
		Args:          []any{config.SyncSystem},
		IsTransaction: false,
	})

	if err != nil {
		ctx.InsertMsg(err, appctx.CustomContextMsg{
			Target: msg.SYNC_TAGET,
			Code:   msg.SYNC___MASTER_MANAGE_DB_SELECT_FAILED,
		}, appctx.CustomContextLogFormat{
			Fmt:  "system:%s, query : %s",
			Args: []any{config.SyncSystem, config.Config.Cmd.Db.Query.Manage.DbSyncList},
		})
		return nil
	}

	if len(data) == 0 {
		return []string{}
	}
	ret := make([]string, 0, len(data))

	for idx := range data {
		if len(data[idx]) != 1 {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt:  "system:%s, total : %d, idx : %d",
				Args: []any{config.SyncSystem, len(data), idx},
			})
			return nil
		}

		conv, convOk := data[idx][0].(string)
		if !convOk {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt:  "system:%s, data:%v",
				Args: []any{config.SyncSystem, data[idx][0]},
			})
			return nil
		}

		ret = append(ret, conv)
	}

	return ret
}
