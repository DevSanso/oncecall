package plan

import (
	"context"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"testing"
)

func TestGroupPlanOnlySync(t *testing.T) {
	g := state.NewGroupSharedState(context.Background())
	g.Create("sync")
	g.Create("read")
	s := g.Get("sync")
	r := g.Get("read")

	defer s.Close()
	defer r.Close()
	defer g.Close()

	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType:  string(define.DUCKDB),
		Name:    ":memory:",
		MaxConn: 3,
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	if err := r.PushConnPool("read1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	if err := r.PushConnPool("read2", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	if err := r.PushConnPool("read3", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	config.SyncIdent = "test1"
	config.SyncGroup = "sync"

	planCfg := cfg.PlanConfig{
		Type: string(PlanTypeGroup),
		Group: &cfg.GroupPlanConfig{
			Interval: struct {
				Sec int `toml:"sec"`
			}{Sec: 0},
			IsSerial: true,
			Group:    "read",
			Init: &struct {
				Self []struct {
					Query        string `toml:"query"`
					TriggerQuery string `toml:"trigger"`
				} `toml:"self"`
				Group []struct {
					Query        string `toml:"query"`
					TriggerQuery string `toml:"trigger"`
				} `toml:"group"`
			}{Self: []struct {
				Query        string `toml:"query"`
				TriggerQuery string `toml:"trigger"`
			}{
				struct {
					Query        string `toml:"query"`
					TriggerQuery string `toml:"trigger"`
				}{
					Query:        "create table a ( id int, total int) ",
					TriggerQuery: "select 1",
				},
			}, Group: nil},
			Plans: struct {
				Read []struct {
					ReadPlan cfg.ScriptQueryPlan `toml:"read_plan"`
				} `toml:"read"`
				Sync cfg.ScriptQueryPlan `toml:"sync"`
			}{Sync: cfg.ScriptQueryPlan{
				Bind:   nil,
				Tran:   true,
				Query:  "INSERT INTO a (id, total) select 1, (select count(*) from a)",
				IsNext: nil,
			}},
		},
	}

	testPlan := GroupPlanV1{}
	if err := testPlan.Init("testing", g, &metric.SimpleMetricExtension{}, planCfg); err != nil {
		t.Fatal(err.Error())
	}

	checkP, pErr := s.GetConnPool("test1")
	if pErr != nil {
		t.Fatal(pErr.Error())
	}

	planS, psErr := NewPlanState(context.Background(), &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{})
	if psErr != nil {
		t.Fatal(psErr.Error())
	}

	if err := testPlan.Run(planS, false); err != nil {
		t.Fatal(err.Error())
	}

	data, _, _, dataErr := checkP.RunQuery(context.Background(), &types.QueryArgs{
		Query: "select id, total from a",
		Args:  nil,
	})
	if dataErr != nil {
		t.Fatal(dataErr.Error())
	}

	if len(data) != 1 || len(data[0]) != 1 {
		t.Fatal("no data")
	}

	if data[0][0] != int32(3) {
		t.Fatalf("eq %d != %d\n", data[0][0], int32(3))
	}
}
