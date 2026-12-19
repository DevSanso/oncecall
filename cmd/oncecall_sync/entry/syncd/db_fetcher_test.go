package syncd

import (
	"context"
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
	config.Config.Cmd.Db.Query.Sync.ConnList = `SELECT "group", ident ,dbtype, server, name, id , password, maxconn FROM conn_list where system=? `
	config.Config.Cmd.Db.Query.Sync.SelfConnInfo = `SELECT "group", ident, dbtype, server, name, id , password, maxconn 
														FROM conn_list where system=? and "group"=? and ident=? `
	config.Config.Cmd.Db.Query.Sync.ConnOption = `SELECT "key", "value" FROM conn_opt where system=? and "group"=? and ident=? `
	config.Config.Cmd.Db.Query.Sync.Plan = `SELECT  
     CAST(
        CASE
            WHEN hash(s.script_data)  > 9223372036854775807
            THEN CAST(hash(s.script_data) AS HUGEINT) - 18446744073709551616
            ELSE CAST(hash(s.script_data)  AS HUGEINT)
        END
        AS BIGINT
    ) ,s.script_name, s.script_data, s.p_type 
			from scripts s where system = $1 `

	config.SyncSystem = "Test"
	config.SyncGroup = "TestGroup"
	config.SyncIdent = "ident5"

	manage.ManageP, _ = connpool.NewConnPool(context.Background(), "manage", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, nil)

	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `CREATE TABLE conn_list (system text, "group" text, ident text, dbtype text, server text, name text, id text, password text, maxconn int)`,
		Args:          nil,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}

	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `CREATE TABLE conn_opt (system text, "group" text, ident text, "key" text, "value" text)`,
		Args:          nil,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}

	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `CREATE TABLE scripts (system text, script_name text, p_type text, script_data text)`,
		Args:          nil,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}

	connInsertData := [][]any{
		{config.SyncSystem, config.SyncGroup, "ident1", "duckdb", "localhost", "db", "user", "user password", int32(1)},
		{config.SyncSystem, config.SyncGroup, "ident2", "postgres", "localhost", "db", "user", "user password", int32(1)},
		{config.SyncSystem, config.SyncGroup, "ident3", "odbc", "localhost", "db", "user", "user password", int32(1)},
		{config.SyncSystem, config.SyncGroup, "ident4", "ssh", "localhost", "db", "user", "user password", int32(1)},
		{config.SyncSystem, config.SyncGroup, "ident5", "mysql", "localhost", "db", "user", "user password", int32(1)},
	}

	connOptInsertData := [][]any{
		{config.SyncSystem, config.SyncGroup, "ident1", "value", "1234"},
		{config.SyncSystem, config.SyncGroup, "ident2", "value", "1234"},
		{config.SyncSystem, config.SyncGroup, "ident3", "value", "1234"},
		{config.SyncSystem, config.SyncGroup, "ident4", "value", "1234"},
		{config.SyncSystem, config.SyncGroup, "ident5", "value", "1234"},
	}

	planInsertData := [][]any{
		{config.SyncSystem, "test", "SIMPLE", "dummy"},
		{config.SyncSystem, "test", "GROUP", "dummy"},
		{config.SyncSystem, "test", "FETCHGROUP", "dummy"},
	}

	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `INSERT INTO conn_list values(?,?,?,?,?,?,?,?,?)`,
		Args:          connInsertData,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}

	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `INSERT INTO conn_opt values(?,?,?,?,?)`,
		Args:          connOptInsertData,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}

	if err := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query:         `INSERT INTO scripts values(?,?,?,?)`,
		Args:          planInsertData,
		IsTransaction: false,
	}); err != nil {
		t.Fatal(err)
	}

	fetcher := NewDbFetcher()
	_, connErr := fetcher.ConnList(context.Background())
	if connErr != nil {
		t.Fatal(connErr)
	}

	_, selfErr := fetcher.Self(context.Background())
	if selfErr != nil {
		t.Fatal(selfErr)
	}
	_, planErr := fetcher.Plan(context.Background())
	if planErr != nil {
		t.Fatal(planErr)
	}
}
