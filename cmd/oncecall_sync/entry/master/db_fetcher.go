package master

import (
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/connpool/types"
	"oncecall/msg"
)

type DbFetcher interface {
	ListSyncdIdent(ctx *appctx.CustomContext) []vo.SyncdIdent
}

type implDbFetcher struct{}

func NewDbFetcher() DbFetcher {
	return &implDbFetcher{}
}

func (i implDbFetcher) ListSyncdIdent(ctx *appctx.CustomContext) []vo.SyncdIdent {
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
		return []vo.SyncdIdent{}
	}
	ret := make([]vo.SyncdIdent, 0, len(data))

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

		gConv, gConvOk := data[idx][0].(string)
		if !gConvOk {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt:  "group failed, system:%s, data:%v",
				Args: []any{config.SyncSystem, data[idx][0]},
			})
			return nil
		}

		iConv, iConvOk := data[idx][1].(string)
		if !iConvOk {
			ctx.InsertMsg(err, appctx.CustomContextMsg{
				Target: msg.SYNC_TAGET,
				Code:   msg.SYNC___MASTER_MANAGE_DB_SELECT_DATA_FETCH_FAILED,
			}, appctx.CustomContextLogFormat{
				Fmt:  "ident failed, system:%s, data:%v",
				Args: []any{config.SyncSystem, data[idx][1]},
			})
			return nil
		}

		ret = append(ret, vo.SyncdIdent{Group: gConv, Ident: iConv})
	}

	return ret
}
