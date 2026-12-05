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
	"time"
)

func TestSimplePlanOnlySync(t *testing.T) {
	g := state.NewGroupSharedState(context.Background())
	g.Create("")
	s := g.Get("")
	defer s.Close()
	defer g.Close()
	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	config.SyncIdent = "test1"

	planCfg := cfg.PlanConfig{
		Simple: &cfg.SimplePlanConfig{
			Interval: struct {
				Sec int `toml:"sec"`
			}{Sec: 1},
			Plans: struct {
				VmLang *string `toml:"vm_lang"`
				Read   []struct {
					ReadGroup string              `toml:"group"`
					ReadIdent string              `toml:"identifier"`
					ReadPlan  cfg.ScriptQueryPlan `toml:"read_plan"`
				} `toml:"read"`
				Sync cfg.ScriptQueryPlan `toml:"sync"`
			}{VmLang: nil, Read: []struct {
				ReadGroup string              `toml:"group"`
				ReadIdent string              `toml:"identifier"`
				ReadPlan  cfg.ScriptQueryPlan `toml:"read_plan"`
			}{}, Sync: cfg.ScriptQueryPlan{
				Tran:  true,
				Query: "insert into t1(a) values(1)",
			},
			},
		},
	}

	testPlan := SimplePlanV1{}
	if err := testPlan.Init(g, &metric.SimpleMetricExtension{}, planCfg); err != nil {
		t.Fatal(err.Error())
	}

	checkP, pErr := s.GetConnPool("test1")
	if pErr != nil {
		t.Fatal(pErr.Error())
	}

	createTErr := checkP.RunExecute(context.Background(), &types.ExecArgs{
		Query: "create table t1 (a int)",
		Args:  nil,
	})
	if createTErr != nil {
		t.Fatal(createTErr.Error())
	}

	planS, psErr := NewPlanState(context.Background(), &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{})
	if psErr != nil {
		t.Fatal(psErr.Error())
	}

	if err := testPlan.Run(planS, false); err != nil {
		t.Fatal(err.Error())
	}

	data, _, _, dataErr := checkP.RunQuery(context.Background(), &types.QueryArgs{
		Query: "select a from t1",
		Args:  nil,
	})
	if dataErr != nil {
		t.Fatal(dataErr.Error())
	}

	if len(data) != 1 || len(data[0]) != 1 {
		t.Fatal("no data")
	}

	if data[0][0] != int32(1) {
		t.Fatalf("eq %d != %d\n", data[0][0], int32(1))
	}
}

func TestSimplePlanCheckTimeout(t *testing.T) {
	timeCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	g := state.NewGroupSharedState(timeCtx)
	g.Create("")
	s := g.Get("")
	defer s.Close()
	defer g.Close()
	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	config.SyncIdent = "test1"

	planCfg := cfg.PlanConfig{
		Simple: &cfg.SimplePlanConfig{
			Interval: struct {
				Sec int `toml:"sec"`
			}{Sec: 1},
			Plans: struct {
				VmLang *string `toml:"vm_lang"`
				Read   []struct {
					ReadGroup string              `toml:"group"`
					ReadIdent string              `toml:"identifier"`
					ReadPlan  cfg.ScriptQueryPlan `toml:"read_plan"`
				} `toml:"read"`
				Sync cfg.ScriptQueryPlan `toml:"sync"`
			}{VmLang: nil, Read: []struct {
				ReadGroup string              `toml:"group"`
				ReadIdent string              `toml:"identifier"`
				ReadPlan  cfg.ScriptQueryPlan `toml:"read_plan"`
			}{}, Sync: cfg.ScriptQueryPlan{
				Tran:  true,
				Query: "insert into t1(a) values(1)",
			},
			},
		},
	}

	testPlan := SimplePlanV1{}
	if err := testPlan.Init(g, &metric.SimpleMetricExtension{}, planCfg); err != nil {
		t.Fatal(err.Error())
	}

	checkP, pErr := s.GetConnPool("test1")
	if pErr != nil {
		t.Fatal(pErr.Error())
	}

	createTErr := checkP.RunExecute(context.Background(), &types.ExecArgs{
		Query: "create table t1 (a int)",
		Args:  nil,
	})
	if createTErr != nil {
		t.Fatal(createTErr.Error())
	}

	planS, psErr := NewPlanState(context.Background(), &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{})
	if psErr != nil {
		t.Fatal(psErr.Error())
	}
	time.Sleep(4 * time.Second)
	if err := testPlan.Run(planS, false); err == nil {
		t.Fatal("maybe not checking timeout")
	}

}

func TestSimplePlanSqlCacheDB(t *testing.T) {
	g := state.NewGroupSharedState(context.Background())
	g.Create("sync")
	g.Create("read")
	syncG := g.Get("sync")
	readG := g.Get("read")

	defer g.Close()
	if err := syncG.PushConnPool("test1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	if err := readG.PushConnPool("read1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}
	if err := readG.PushConnPool("read2", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	config.SyncGroup = "sync"
	config.SyncIdent = "test1"

	planCfg := cfg.PlanConfig{
		Simple: &cfg.SimplePlanConfig{
			Interval: struct {
				Sec int "toml:\"sec\""
			}{
				Sec: 1,
			},

			Init: &struct {
				Self []struct {
					Query        string "toml:\"query\""
					TriggerQuery string "toml:\"trigger\""
				} "toml:\"self\""
				Read map[int]struct {
					Query        []string "toml:\"query\""
					TriggerQuery string   "toml:\"trigger\""
				} "toml:\"read\""
			}{
				Self: []struct {
					Query        string "toml:\"query\""
					TriggerQuery string "toml:\"trigger\""
				}{
					struct {
						Query        string "toml:\"query\""
						TriggerQuery string "toml:\"trigger\""
					}{
						Query:        "create table t1(a int, s1 text, s2 text)",
						TriggerQuery: "select 1",
					},
					struct {
						Query        string "toml:\"query\""
						TriggerQuery string "toml:\"trigger\""
					}{
						Query:        "SET lambda_syntax='ENABLE_SINGLE_ARROW'",
						TriggerQuery: "select 1",
					},
				},
				Read: map[int]struct {
					Query        []string "toml:\"query\""
					TriggerQuery string   "toml:\"trigger\""
				}{
					0: {
						Query:        []string{"SET lambda_syntax='ENABLE_SINGLE_ARROW'"},
						TriggerQuery: "select 1",
					},
					1: {
						Query:        []string{"SET lambda_syntax='ENABLE_SINGLE_ARROW'"},
						TriggerQuery: "select 1",
					},
				},
			},

			Plans: struct {
				VmLang *string "toml:\"vm_lang\""
				Read   []struct {
					ReadGroup string              "toml:\"group\""
					ReadIdent string              "toml:\"identifier\""
					ReadPlan  cfg.ScriptQueryPlan "toml:\"read_plan\""
				} "toml:\"read\""
				Sync cfg.ScriptQueryPlan "toml:\"sync\""
			}{
				Read: []struct {
					ReadGroup string              "toml:\"group\""
					ReadIdent string              "toml:\"identifier\""
					ReadPlan  cfg.ScriptQueryPlan "toml:\"read_plan\""
				}{
					struct {
						ReadGroup string              "toml:\"group\""
						ReadIdent string              "toml:\"identifier\""
						ReadPlan  cfg.ScriptQueryPlan "toml:\"read_plan\""
					}{
						ReadGroup: "read", ReadIdent: "read1", ReadPlan: cfg.ScriptQueryPlan{
							Query: `SELECT 2 AS a,  array_to_string(
								    list_transform(
								        range(256), 
								        x -> 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'[1 + floor(random() * 62)::INT]
								    ), 
								    ''
							) AS random_str FROM generate_series(1, 1000)`,
							Tran: false,
						},
					},
					struct {
						ReadGroup string              "toml:\"group\""
						ReadIdent string              "toml:\"identifier\""
						ReadPlan  cfg.ScriptQueryPlan "toml:\"read_plan\""
					}{
						ReadGroup: "read", ReadIdent: "read2", ReadPlan: cfg.ScriptQueryPlan{
							Query: `SELECT 2 AS a,  array_to_string(
								    list_transform(
								        range(256), 
								        x -> 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'[1 + floor(random() * 62)::INT]
								    ), 
								    ''
							) AS random_str FROM generate_series(1, 10)`,
							Tran: false,
						},
					},
				},
				Sync: cfg.ScriptQueryPlan{
					Bind: &struct {
						Vm *struct {
							Lang   string "toml:\"lang\""
							Script string "toml:\"script\""
						} "toml:\"vm\""
						Prev bool "toml:\"prev\""
						SQL  *struct {
							Query         string "toml:\"query\""
							IsTransaction bool   "toml:\"is_tran\""
						} "toml:\"sql\""
					}{
						SQL: &struct {
							Query         string "toml:\"query\""
							IsTransaction bool   "toml:\"is_tran\""
						}{
							Query: "select p0.a + p1.a as num, p0.random_str, p1.random_str from plan0 p0, plan1 p1",
						},
					},
					Tran:  true,
					Query: "insert into t1(a, s1, s2) values(?,?,?)",
				},
			},
		},
	}

	testPlan := SimplePlanV1{}
	met := &metric.SimpleMetricExtension{}
	if err := testPlan.Init(g, met, planCfg); err != nil {
		t.Fatal(err.Error())
	}

	checkP, pErr := syncG.GetConnPool("test1")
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
	t.Log(met.Print())
	data, _, _, dataErr := checkP.RunQuery(context.Background(), &types.QueryArgs{
		Query: "select a from t1",
		Args:  nil,
	})
	if dataErr != nil {
		t.Fatal(dataErr.Error())
	}

	if len(data) != 10000 || len(data[0]) != 1 {
		t.Fatal("no data")
	}

	if data[0][0] != int32(4) {
		t.Fatalf("eq %d != %d\n", data[0][0], int32(2))
	}

	data, selectErr := planS.sqlDB.Select(context.Background(), `SELECT p0.c + p1.c 
    	FROM (select count(*) as c from plan0) p0, (select count(*) as c from plan1) p1`, false)
	if selectErr != nil {
		t.Fatal(selectErr.Error())
	}

	if len(data) > 0 && len(data[0]) > 0 {
		if data[0][0] != int64(0) {
			t.Fatalf("can't trunc cache table %v", data[0][0])
		}

	} else {
		t.Fatal("not exists count row")
	}
}
