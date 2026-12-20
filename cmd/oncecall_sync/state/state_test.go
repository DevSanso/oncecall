package state

import (
	"context"
	"oncecall/appctx"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"testing"
)

func genTestState(c context.Context) SharedState {
	return newSharedState(appctx.WithStdContext(c))
}

func TestCreateConn(t *testing.T) {
	s := genTestState(context.Background())
	defer s.Close()
	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, nil); err != nil {
		t.Fatal(err.Error())
	}

	if _, pErr := s.GetConnPool("test1"); pErr != nil {
		t.Fatal(pErr.Error())
	} else {
		s.PopConnPool("test1")
	}
}

func TestCreateConnAndClose(t *testing.T) {
	s := genTestState(context.Background())
	defer s.Close()
	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, nil); err != nil {
		t.Fatal(err.Error())
	}
	var p1 types.ConnPool
	if p, pErr := s.GetConnPool("test1"); pErr != nil {
		t.Fatal(pErr.Error())
	} else {
		p1 = p
		s.PopConnPool("test1")
	}

	if err := p1.RunExecute(context.Background(), &types.ExecArgs{
		Query:         "select 1",
		Args:          nil,
		IsTransaction: false,
	}); err == nil {
		t.Fatal("pop conn not closed")
	}

	if checkP, _ := s.GetConnPool("test1"); checkP != nil {
		t.Fatal("pop conn not deleted")
	}

}

func TestCreateConnAndGlobalClose(t *testing.T) {
	s := genTestState(context.Background())
	if err := s.PushConnPool("test1", types.ConnConfig{
		DBType: string(define.DUCKDB),
		Name:   ":memory:",
	}, &metric.SimpleMetricExtension[float64]{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, &log.NoLogLoggerExtension{}, nil); err != nil {
		t.Fatal(err.Error())
	}
	var p1 types.ConnPool
	if p, pErr := s.GetConnPool("test1"); pErr != nil {
		t.Fatal(pErr.Error())
	} else {
		p1 = p
	}

	_ = s.Close()

	if err := p1.RunExecute(context.Background(), &types.ExecArgs{
		Query:         "select 1",
		Args:          nil,
		IsTransaction: false,
	}); err == nil {
		t.Fatal("pop conn not closed")
	}

	if checkP, _ := s.GetConnPool("test1"); checkP != nil {
		t.Fatal("pop conn not deleted")
	}

}
