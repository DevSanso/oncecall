package plan

import (
	"context"
	"oncecall/appctx"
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

func genTestState(c context.Context) state.SharedState {
	return state.NewSharedState(appctx.WithStdContext(c))
}

func TestSimplePlanOnlySync(t *testing.T) {
	s := genTestState(context.Background())
	defer s.Close()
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
					ReadIdent string              `toml:"identifier"`
					ReadPlan  cfg.ScriptQueryPlan `toml:"read_plan"`
				} `toml:"read"`
				Sync cfg.ScriptQueryPlan `toml:"sync"`
			}{VmLang: nil, Read: []struct {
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
	if err := testPlan.Init(s, planCfg); err != nil {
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
	s := genTestState(timeCtx)
	defer s.Close()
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
					ReadIdent string              `toml:"identifier"`
					ReadPlan  cfg.ScriptQueryPlan `toml:"read_plan"`
				} `toml:"read"`
				Sync cfg.ScriptQueryPlan `toml:"sync"`
			}{VmLang: nil, Read: []struct {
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
	if err := testPlan.Init(s, planCfg); err != nil {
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
