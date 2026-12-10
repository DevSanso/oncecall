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

func TestFetchGroupPlanAsyncSync(t *testing.T) {
	commitCount := 100
	planPonfig := cfg.PlanConfig{
		Type: string(PlanTypeFetchGroup),
		FetchGroup: &cfg.FetchGroupPlanRoot{
			Interval: struct {
				Sec int `toml:"sec"`
			}{},
			IsSerial: false,
			Group:    "read",
			Filter:   nil,
			Init: &struct {
				Self []struct {
					Query        string `toml:"query"`
					TriggerQuery string `toml:"trigger"`
				} `toml:"self"`
				Read []struct {
					Query        string `toml:"query"`
					TriggerQuery string `toml:"trigger"`
				} `toml:"read"`
			}{
				Self: []struct {
					Query        string `toml:"query"`
					TriggerQuery string `toml:"trigger"`
				}{
					{Query: "create table data (id int, id_hash text, subid int, detail text) ", TriggerQuery: "select 1"},
				},
				Read: []struct {
					Query        string `toml:"query"`
					TriggerQuery string `toml:"trigger"`
				}{
					{
						Query: `
							create table  data (id int, id_hash text, subid int, detail text);
	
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
							FROM range(20000) t(i);
						`,
						TriggerQuery: "select 1",
					},
				},
			},
			Plans: struct {
				Read struct {
					Query string `toml:"query"`
				}
				Self struct {
					CommitCount   *int   `toml:"commit_count"`
					Query         string `toml:"query"`
					IsTransaction bool   `toml:"is_tran"`
				}
			}{
				Read: struct {
					Query string `toml:"query"`
				}{Query: "select id , id_hash , subid , detail from data order by id "},
				Self: struct {
					CommitCount   *int   `toml:"commit_count"`
					Query         string `toml:"query"`
					IsTransaction bool   `toml:"is_tran"`
				}{
					CommitCount:   &commitCount,
					Query:         "INSERT INTO data (id, id_hash, subid, detail) values (?, ?, ?, ?)",
					IsTransaction: true,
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
	testPlan := FetchGroupPlanV1{}
	if err := testPlan.Init("testing", g, &epel, &log.TestCaseLogLoggerExtension{T: t}, planPonfig); err != nil {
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
