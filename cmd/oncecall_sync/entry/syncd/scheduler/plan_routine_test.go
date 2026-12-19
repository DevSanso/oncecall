package scheduler

import (
	"context"
	"oncecall/appctx"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"runtime"
	"time"

	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/plan/v1"
	"oncecall/cmd/oncecall_sync/state"
	"testing"
)

func TestGroupTest(t *testing.T) {
	runtime.GOMAXPROCS(4)
	config.SyncGroup = "sync"
	config.SyncIdent = "test1"

	planCfg := cfg.PlanConfig{
		Type: string(plan.PlanTypeGroup),
		Group: &cfg.GroupPlanRoot{
			Interval: struct {
				Sec int `toml:"sec"`
			}{Sec: 1},
			IsSerial: false,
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
					Query:        "create table if not exists a ( id int, total int) ",
					TriggerQuery: "select 1",
				},
			}, Group: nil},
			Plans: struct {
				Read []struct {
					ReadPlan cfg.BindQueryPlan `toml:"read_plan"`
				} `toml:"read"`
				Sync cfg.BindQueryPlan `toml:"sync"`
			}{Sync: cfg.BindQueryPlan{
				Bind:   nil,
				Tran:   true,
				Query:  "INSERT INTO a (id) select 1",
				IsNext: nil,
			}},
		},
	}
	t.Log("new shared state")
	g := state.NewGroupSharedState(appctx.WithStdContext(context.Background()))

	t.Log("new roution")
	roution := newPlanSchedGoroutine(&log.TestCaseLogLoggerExtension{T: t}, &metric.SimpleMetricExtension[float64]{}, 1, g, "test", planCfg)

	t.Log("try roution run")
	if err := roution.Run(); err == nil {
		t.Fatal("plan init failed not catch")
	}

	s := g.Create("sync")
	r := g.Create("read")

	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType:  string(define.DUCKDB),
		Name:    ":memory:",
		MaxConn: 3,
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, nil); err != nil {
		t.Fatal(err.Error())
	}

	if err := r.PushConnPool("read1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, nil); err != nil {
		t.Fatal(err.Error())
	}
	if err := roution.Run(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second * 20)
	roution.Close()

	conn, connErr := s.GetConnPool("test1")
	if connErr != nil {
		t.Fatal(connErr)
	}

	data, _, _, dataErr := conn.RunQuery(context.Background(), &types.QueryArgs{
		Query:         "select cast(count(*) as int4) from a",
		Args:          nil,
		IsTransaction: false,
	})
	if dataErr != nil {
		t.Fatal(dataErr)
	}

	if len(data) <= 0 && len(data[0]) <= 0 {
		t.Fatalf("not data %v\n", data)
	}

	if data[0][0].(int32) <= 0 {
		t.Fatalf("insert not working %v\n", data[0][0])
	}

	time.Sleep(time.Second * 1)

	if roution.isRunning.Load() != false {
		t.Fatal("roution not stop")
	}

}
