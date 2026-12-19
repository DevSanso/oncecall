package scheduler

import (
	"context"
	"oncecall/appctx"
	"oncecall/cmd/oncecall_sync/entry/vo"
	"oncecall/cmd/oncecall_sync/global/config"
	"oncecall/cmd/oncecall_sync/plan/v1"
	"oncecall/cmd/oncecall_sync/state"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"testing"
	"time"
)

var (
	PoolCmdMetric metric.MetricExtension[types.CmdMetricData] = &metric.TTLMetricExtension[types.CmdMetricData]{}
)
var (
	initData = []vo.SyncdPlanData{
		{Hash: 0, Name: "fetchgroup1", Type: string(plan.PlanTypeFetchGroup), Data: `p_type = "group"
			[group]
			interval.sec = 1
			is_serial = false
			group = "read"
			
			[group.init]
			
			[[group.init.self]]
			query = "create table if not exists a_1 ( id int, total int)"
			trigger = "select 1"
			is_tran = true
			
			[group.plan]
			
			[group.plan.sync]
			is_tran = true
			query = "INSERT INTO a_1 (id) select 1"`},

		{Hash: 1, Name: "fetchgroup2", Type: string(plan.PlanTypeFetchGroup), Data: `p_type = "group"
			[group]
			interval.sec = 1
			is_serial = false
			group = "read"
			
			[group.init]
			
			[[group.init.self]]
			query = "create table if not exists a_2 ( id int, total int)"
			trigger = "select 1"
			is_tran = true
			
			[group.plan]
			
			[group.plan.sync]
			is_tran = true
			query = "INSERT INTO a_2 (id) select 1"`},

		{Hash: 2, Name: "fetchgroup3", Type: string(plan.PlanTypeFetchGroup), Data: `p_type = "group"
			[group]
			interval.sec = 1
			is_serial = false
			group = "read"
			
			[group.init]
			
			[[group.init.self]]
			query = "create table if not exists a_3 ( id int, total int)"
			trigger = "select 1"
			is_tran = true
			
			[group.plan]
			
			[group.plan.sync]
			is_tran = true
			query = "INSERT INTO a_3 (id) select 1"`},
	}

	newData = []vo.SyncdPlanData{
		initData[0],
		initData[1],
		initData[2],
		{Hash: 4, Name: "fetchgroup4", Type: string(plan.PlanTypeFetchGroup), Data: `p_type = "group"
			[group]
			interval.sec = 1
			is_serial = false
			group = "read"
			
			[group.init]
			
			[[group.init.self]]
			query = "create table if not exists a_4 ( id int, total int)"
			trigger = "select 1"
			is_tran = true
			
			[group.plan]
			
			[group.plan.sync]
			is_tran = true
			query = "INSERT INTO a_4 (id) select 1"`},
		{Hash: 5, Name: "fetchgroup5", Type: string(plan.PlanTypeFetchGroup), Data: `p_type = "group"
			[group]
			interval.sec = 1
			is_serial = false
			group = "read"
			
			[group.init]
			
			[[group.init.self]]
			query = "create table if not exists a_5 ( id int, total int)"
			trigger = "select 1"
			is_tran = true
			
			[group.plan]
			
			[group.plan.sync]
			is_tran = true
			query = "INSERT INTO a_5 (id) select 1"`},
	}

	deletData = []vo.SyncdPlanData{
		{Hash: 6, Name: "fetchgroup6", Type: string(plan.PlanTypeFetchGroup), Data: `p_type = "group"
			[group]
			interval.sec = 1
			is_serial = false
			group = "read"
			
			[group.init]
			
			[[group.init.self]]
			query = "create table if not exists a_6 ( id int, total int)"
			trigger = "select 1"
			is_tran = true
			
			[group.plan]
			
			[group.plan.sync]
			is_tran = true
			query = "INSERT INTO a_6 (id) select 1"`},
	}
)

func TestScheduler(t *testing.T) {

	g := state.NewGroupSharedState(appctx.WithStdContext(context.Background()))

	config.SyncIdent = "test1"
	config.SyncGroup = "sync"
	config.SyncSystem = "temp"

	s := g.Create("sync")
	r := g.Create("read")

	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType:  string(define.DUCKDB),
		Name:    ":memory:",
		MaxConn: 3,
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, PoolCmdMetric); err != nil {
		t.Fatal(err.Error())
	}

	if err := r.PushConnPool("read1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, PoolCmdMetric); err != nil {
		t.Fatal(err.Error())
	}

	sched := NewPlanScheduler(g, &log.TestCaseLogLoggerExtension{T: t}, &metric.SimpleMetricExtension[float64]{})
	schedCtx := appctx.WithStdContext(context.Background())
	if err := sched.DisPatch(initData); err != nil {
		t.Fatal(err)
	}

	if err := schedCtx.Err(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(time.Second * 10)
	{
		tempMap := make(map[string]*planSchedGoroutine)
		sched.planRoutine.RawRead(tempMap)

		if len(tempMap) != 3 {
			t.Fatalf("plan goroutine map not size %d != %d", len(tempMap), 3)
		}

		for _, val := range tempMap {
			if !val.IsRunning() {
				t.Fatalf("is stop : %s", val.planName)
			}
		}
	}

	t.Log(PoolCmdMetric.Print())
}

func TestExtendScheduler(t *testing.T) {

	g := state.NewGroupSharedState(appctx.WithStdContext(context.Background()))

	config.SyncIdent = "test1"
	config.SyncGroup = "sync"
	config.SyncSystem = "temp"

	s := g.Create("sync")
	r := g.Create("read")

	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType:  string(define.DUCKDB),
		Name:    ":memory:",
		MaxConn: 3,
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, PoolCmdMetric); err != nil {
		t.Fatal(err.Error())
	}

	if err := r.PushConnPool("read1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, PoolCmdMetric); err != nil {
		t.Fatal(err.Error())
	}

	sched := NewPlanScheduler(g, &log.TestCaseLogLoggerExtension{T: t}, &metric.SimpleMetricExtension[float64]{})
	schedCtx := appctx.WithStdContext(context.Background())
	if err := sched.DisPatch(initData); err != nil {
		t.Fatal(err)
	}

	if err := schedCtx.Err(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(time.Second * 4)
	if err := sched.DisPatch(newData); err != nil {
		t.Fatal(err)
	}

	{
		tempMap := make(map[string]*planSchedGoroutine)
		sched.planRoutine.RawRead(tempMap)

		if len(tempMap) != 5 {
			t.Fatalf("plan goroutine map not size %d != %d", len(tempMap), 3)
		}

		for _, val := range tempMap {
			if !val.IsRunning() {
				t.Fatalf("is stop : %s", val.planName)
			}
		}
	}

	t.Log(PoolCmdMetric.Print())
}

func TestDeleteScheduler(t *testing.T) {

	g := state.NewGroupSharedState(appctx.WithStdContext(context.Background()))

	config.SyncIdent = "test1"
	config.SyncGroup = "sync"
	config.SyncSystem = "temp"

	s := g.Create("sync")
	r := g.Create("read")

	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType:  string(define.DUCKDB),
		Name:    ":memory:",
		MaxConn: 3,
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, PoolCmdMetric); err != nil {
		t.Fatal(err.Error())
	}

	if err := r.PushConnPool("read1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, PoolCmdMetric); err != nil {
		t.Fatal(err.Error())
	}

	sched := NewPlanScheduler(g, &log.TestCaseLogLoggerExtension{T: t}, &metric.SimpleMetricExtension[float64]{})
	schedCtx := appctx.WithStdContext(context.Background())
	if err := sched.DisPatch(initData); err != nil {
		t.Fatal(err)
	}

	if err := schedCtx.Err(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(time.Second * 4)
	if err := sched.DisPatch(newData); err != nil {
		t.Fatal(err)
	}

	{
		tempMap := make(map[string]*planSchedGoroutine)
		sched.planRoutine.RawRead(tempMap)

		if len(tempMap) != 5 {
			t.Fatalf("plan goroutine map not size %d != %d", len(tempMap), 5)
		}

		for _, val := range tempMap {
			if !val.IsRunning() {
				t.Fatalf("is stop : %s", val.planName)
			}
		}
	}

	if err := sched.DisPatch(deletData); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second * 4)
	{
		tempMap := make(map[string]*planSchedGoroutine)
		sched.planRoutine.RawRead(tempMap)

		if len(tempMap) != 1 {
			t.Fatalf("plan goroutine map not size %d != %d", len(tempMap), 1)
		}

		for _, val := range tempMap {
			if !val.IsRunning() {
				t.Fatalf("is stop : %s", val.planName)
			}
		}
	}

	if err := sched.DisPatch([]vo.SyncdPlanData{}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second * 4)
	{
		tempMap := make(map[string]*planSchedGoroutine)
		sched.planRoutine.RawRead(tempMap)

		if len(tempMap) != 0 {
			t.Fatalf("plan goroutine map not size %d != %d", len(tempMap), 0)
		}
	}
	t.Log(PoolCmdMetric.Print())
}
