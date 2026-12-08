package plan

import (
	"context"
	"oncecall/cmd/oncecall_sync/cfg"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/global/manage"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/connpool"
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
				Query:  "INSERT INTO a (id) select 1",
				IsNext: nil,
			}},
		},
	}
	var epel = metric.SimpleMetricExtension{}
	testPlan := GroupPlanV1{}
	if err := testPlan.Init("testing", g, &epel, &log.NoLogLoggerExtension{}, planCfg); err != nil {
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

	t.Log(epel.Print())

	data, _, _, dataErr := checkP.RunQuery(context.Background(), &types.QueryArgs{
		Query: "select cast( count(*) as int) from a",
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

func TestGroupPlanOnlySyncFilterManageP(t *testing.T) {
	g := state.NewGroupSharedState(context.Background())
	g.Create("sync")
	g.Create("read")
	s := g.Get("sync")
	r := g.Get("read")

	defer s.Close()
	defer r.Close()
	defer g.Close()

	mp, err := connpool.NewConnPool(context.Background(), "manage", types.ConnConfig{
		DBType:  string(define.DUCKDB),
		Name:    ":memory:",
		MaxConn: 3,
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{})

	if err != nil {
		t.Fatal(err)
	}

	manage.ManageP = mp
	if mErr := manage.ManageP.RunExecute(context.Background(), &types.ExecArgs{
		Query: "creata table tempc (ident text); insert into tempc values('read1'), ('read2')",
	}); mErr != nil {
		t.Fatal(mErr)
	}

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
			IsSerial: false,
			Group:    "read",
			Filter: &struct {
				Query     string  "toml:\"query\""
				IsManager bool    "toml:\"is_manager\""
				Ident     *string "toml:\"ident\""
			}{
				IsManager: true,
				Query:     "select ident from tempc",
			},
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
				Query:  "INSERT INTO a (id) select 1",
				IsNext: nil,
			}},
		},
	}
	var epel = metric.SimpleMetricExtension{}
	testPlan := GroupPlanV1{}
	if err := testPlan.Init("testing", g, &epel, &log.NoLogLoggerExtension{}, planCfg); err != nil {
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

	t.Log(epel.Print())

	data, _, _, dataErr := checkP.RunQuery(context.Background(), &types.QueryArgs{
		Query: "select cast( count(*) as int) from a",
		Args:  nil,
	})
	if dataErr != nil {
		t.Fatal(dataErr.Error())
	}

	if len(data) != 1 || len(data[0]) != 1 {
		t.Fatal("no data")
	}

	if data[0][0] != int32(2) {
		t.Fatalf("eq %d != %d\n", data[0][0], int32(2))
	}
}

func TestGroupPlanOnlySyncFilterGroupIdent(t *testing.T) {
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

	if err := r.PushConnPool("read_ident", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	config.SyncIdent = "test1"
	config.SyncGroup = "sync"

	idnetP, pErr := r.GetConnPool("read_ident")
	if pErr != nil {
		t.Fatal(pErr.Error())
	}

	if mErr := idnetP.RunExecute(context.Background(), &types.ExecArgs{
		Query: "create table tempc (ident text); insert into tempc values('read1'), ('read2')",
	}); mErr != nil {
		t.Fatal(mErr)
	}
	IdentGroupF := new(string)
	*IdentGroupF = "read_ident"
	planCfg := cfg.PlanConfig{
		Type: string(PlanTypeGroup),
		Group: &cfg.GroupPlanConfig{
			Interval: struct {
				Sec int `toml:"sec"`
			}{Sec: 0},
			IsSerial: false,
			Group:    "read",
			Filter: &struct {
				Query     string  "toml:\"query\""
				IsManager bool    "toml:\"is_manager\""
				Ident     *string "toml:\"ident\""
			}{
				IsManager: false,
				Ident:     IdentGroupF,
				Query:     "select ident from tempc",
			},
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
				Query:  "INSERT INTO a (id) select 1",
				IsNext: nil,
			}},
		},
	}
	var epel = metric.SimpleMetricExtension{}
	testPlan := GroupPlanV1{}
	if err := testPlan.Init("testing", g, &epel, &log.NoLogLoggerExtension{}, planCfg); err != nil {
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

	t.Log(epel.Print())

	data, _, _, dataErr := checkP.RunQuery(context.Background(), &types.QueryArgs{
		Query: "select cast( count(*) as int) from a",
		Args:  nil,
	})
	if dataErr != nil {
		t.Fatal(dataErr.Error())
	}

	if len(data) != 1 || len(data[0]) != 1 {
		t.Fatal("no data")
	}

	if data[0][0] != int32(2) {
		t.Fatalf("eq %d != %d\n", data[0][0], int32(2))
	}
}

func TestGroupPlanAsyncSync(t *testing.T) {
	planCfg := cfg.PlanConfig{
		Type: string(PlanTypeGroup),
		Group: &cfg.GroupPlanConfig{
			Interval: struct {
				Sec int `toml:"sec"`
			}{Sec: 0},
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
				{
					Query:        "create table data (id int, id_hash text, subid int, detail text) ",
					TriggerQuery: "select 1",
				},
			}, Group: []struct {
				Query        string `toml:"query"`
				TriggerQuery string `toml:"trigger"`
			}{
				{
					Query: `
						create table if not exists data (id int, id_hash text, subid int, detail text);

						INSERT INTO data
						SELECT
							i AS id,
							md5(random()::VARCHAR || i::VARCHAR) AS id_hash,
							(random() * 100000)::INT AS subid,
							(
								SELECT string_agg(
									substr('ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789',
										   (random() * 62)::INT + 1, 1),
									''
								)
								FROM range(400)
							) AS detail
						FROM range(10000) t(i);
					`,
					TriggerQuery: "select 1",
				},
			}},
			Plans: struct {
				Read []struct {
					ReadPlan cfg.ScriptQueryPlan `toml:"read_plan"`
				} `toml:"read"`
				Sync cfg.ScriptQueryPlan `toml:"sync"`
			}{
				Read: []struct {
					ReadPlan cfg.ScriptQueryPlan `toml:"read_plan"`
				}{
					struct {
						ReadPlan cfg.ScriptQueryPlan `toml:"read_plan"`
					}{
						cfg.ScriptQueryPlan{
							Bind:   nil,
							Tran:   false,
							Query:  "select id , id_hash , subid , detail from data ",
							IsNext: nil,
						},
					},
				},
				Sync: cfg.ScriptQueryPlan{
					Bind: &struct {
						Vm *struct {
							Lang   string `toml:"lang"`
							Script string `toml:"script"`
						} `toml:"vm"`
						Prev bool `toml:"prev"`
						SQL  *struct {
							Query         string `toml:"query"`
							IsTransaction bool   `toml:"is_tran"`
						} `toml:"sql"`
					}{Vm: nil, Prev: false, SQL: &struct {
						Query         string `toml:"query"`
						IsTransaction bool   `toml:"is_tran"`
					}{
						Query: "select id , id_hash , subid , detail from plan0 ",
					}},
					Tran:   false,
					Query:  "INSERT INTO data (id, id_hash, subid, detail) values (?, ?, ?, ?)",
					IsNext: nil,
				},
			},
		},
	}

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
		MaxConn: 10,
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

	if err := r.PushConnPool("read4", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}); err != nil {
		t.Fatal(err.Error())
	}

	config.SyncIdent = "test1"
	config.SyncGroup = "sync"

	var epel = metric.SimpleMetricExtension{}
	testPlan := GroupPlanV1{}
	if err := testPlan.Init("testing", g, &epel, &log.TestCaseLogLoggerExtension{T: t}, planCfg); err != nil {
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

	t.Log(epel.Print())

	data, _, _, dataErr := checkP.RunQuery(context.Background(), &types.QueryArgs{
		Query: "select cast( count(*) as int) from data",
		Args:  nil,
	})
	if dataErr != nil {
		t.Fatal(dataErr.Error())
	}

	if len(data) != 1 || len(data[0]) != 1 {
		t.Fatal("no data")
	}

	if data[0][0] != int32(80000) {
		t.Fatalf("eq %d != %d\n", data[0][0], int32(80000))
	}
}
