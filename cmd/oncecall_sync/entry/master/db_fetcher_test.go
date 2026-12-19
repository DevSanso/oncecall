package master

import (
	"context"
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/connpool"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"testing"
)

func TestDbFetchListSyncdIdent(t *testing.T) {
	config.Config.Cmd.Db.Query.Manage.DbSyncList = `SELECT "group", ident FROM conn_list where system = ? `
	config.SyncSystem = "Test"
	config.SyncGroup = "TestGroup"

	manage.ManageP, _ = connpool.NewConnPool(context.Background(), "manage", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, nil)

	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `CREATE TABLE conn_list (system text, "group" text, ident text)`,
		Args:          nil,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}
	insertData := [][]any{
		{config.SyncSystem, config.SyncGroup, "ident1"},
		{config.SyncSystem, config.SyncGroup, "ident2"},
		{config.SyncSystem, config.SyncGroup, "ident3"},
		{config.SyncSystem + "1", config.SyncGroup + "1", "ident4"},
		{config.SyncSystem + "1", config.SyncGroup + "1", "ident5"},
	}
	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `INSERT INTO conn_list(system, "group", ident) values(?,?,?)`,
		Args:          insertData,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}

	fetcher := NewDbFetcher()
	appC := appctx.WithStdContext(context.Background())
	cList := fetcher.ListSyncdIdent(appC)
	if appC.IsErr() {
		t.Fatal(appC.Err())
	}

	if len(cList) != 3 {
		t.Fatalf("%d != 3", len(cList))
	}

	if cList[0].Ident != insertData[0][2] {
		t.Fatalf("%s != %s", cList[0].Ident, insertData[0][2])
	}
	if cList[1].Ident != insertData[1][2] {
		t.Fatalf("%s != %s", cList[1].Ident, insertData[1][2])
	}
	if cList[2].Ident != insertData[2][2] {
		t.Fatalf("%s != %s", cList[2].Ident, insertData[2][2])
	}
}
