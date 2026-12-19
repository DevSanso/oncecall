package connpool

import (
	"context"
	"fmt"
	"hash/crc32"
	"oncecall/connpool/internal/gen"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"oncecall/extension/pool"
	"time"
	"unsafe"
)

type retWrapper struct {
	rows    [][]any
	ty      []types.ConnPoolColType
	colName []string
}
type connPool struct {
	ident string
	conf  types.ConnConfig

	connGenerator gen.Generator

	lExtension log.LoggerLogExtension[any]
	pExtension pool.PoolExtension[types.Conn, retWrapper]

	cmdMetric metric.MetricExtension[types.CmdMetricData]
}

func NewConnPool(ctx context.Context, ident string, info types.ConnConfig,
	metric metric.MetricExtension[float64],
	poolLogExtension log.LoggerLogExtension[any],
	genLogExtension log.LoggerLogExtension[any],
	connLogExtension log.LoggerLogExtension[any],
	cmdMetric metric.MetricExtension[types.CmdMetricData]) (types.ConnPoolCloser, error) {
	var g gen.Generator
	var gErr error
	switch define.POOLType(info.DBType) {
	case define.REDIS:
		g, gErr = gen.NewRedisGenerator(info, connLogExtension)
	case define.LOCAL:
		g, gErr = gen.NewLocalGenerator(info, connLogExtension)
	case define.KAFKA:
		g, gErr = gen.NewKafkaGenerator(info, connLogExtension)
	case define.SSH:
		g, gErr = gen.NewSSHGenerator(info, connLogExtension)
	case define.CASSANDRA:
		g, gErr = gen.NewCassandraGenerator(info, connLogExtension)
	case define.ODBC:
		g, gErr = gen.NewODBCGenerator(info, connLogExtension)
	default:
		g, gErr = gen.NewStdGenerator(info, connLogExtension)
	}

	if gErr != nil {
		return nil, errgen.ErrG.NewError(gErr, "new conn pool failed ident:%s", ident)
	}

	cp := &connPool{
		ident:         ident,
		conf:          info,
		connGenerator: g,
		lExtension:    poolLogExtension,
		cmdMetric:     cmdMetric,
	}

	cp.pExtension = &pool.TimeoutPoolExtension[types.Conn, retWrapper]{
		Name: ident,
		Gen: func(ctx context.Context, l log.LoggerDebugExtension[any]) (types.Conn, error) {
			return cp.connGenerator.Gen(ctx, l)
		},
		Max:         info.MaxConn,
		Metric:      metric,
		Logger:      genLogExtension,
		Context:     ctx,
		IdleTimeout: time.Second * 61,
	}

	poolLogExtension.Debug("create conn pool (ident:%s,server:%s,dbtype:%s)", ident, info.Server, info.DBType)

	return cp, nil
}

func (c *connPool) truncateCmd(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}

func (c *connPool) RunExecute(ctx context.Context, arg *types.ExecArgs) error {
	now := time.Now()
	_, err := c.pExtension.Use(func(data types.Conn) (retWrapper, error) {
		err := data.RunExecute(ctx, arg)
		if err != nil {
			return retWrapper{}, errgen.ErrG.NewError(err, "RunExecute Failed : %s", c.ident)
		}
		return retWrapper{}, nil
	})

	epel := time.Since(now).Seconds()
	if c.cmdMetric != nil {
		queryHash := fmt.Sprintf("%x",
			crc32.ChecksumIEEE(unsafe.Slice(unsafe.StringData(arg.Query), len(arg.Query))))

		c.cmdMetric.Assignment(c.ident, queryHash, types.CmdMetricData{
			LastCall: now.Unix(),
			Cmd:      c.truncateCmd(arg.Query, 1024),
			Epel:     epel,
		})
	}

	return err
}

func (c *connPool) RunQuery(ctx context.Context, arg *types.QueryArgs) (rows [][]any, name []string, ty []types.ConnPoolColType, err error) {
	now := time.Now()
	ret, err := c.pExtension.Use(func(data types.Conn) (retWrapper, error) {
		rows, name, ty, err := data.RunQuery(ctx, arg)
		if err != nil {
			return retWrapper{}, errgen.ErrG.NewError(err, "RunExecute Failed : %s", c.ident)
		}
		return retWrapper{rows, ty, name}, nil
	})

	if err != nil {
		return nil, nil, nil, err
	}
	epel := time.Since(now).Seconds()
	if c.cmdMetric != nil {
		queryHash := fmt.Sprintf("%x",
			crc32.ChecksumIEEE(unsafe.Slice(unsafe.StringData(arg.Query), len(arg.Query))))

		c.cmdMetric.Assignment(c.ident, queryHash, types.CmdMetricData{
			LastCall: now.Unix(),
			Cmd:      c.truncateCmd(arg.Query, 1024),
			Epel:     epel,
		})
	}

	return ret.rows, ret.colName, ret.ty, nil
}

func (c *connPool) RunFetch(ctx context.Context, arg *types.FetchArgs, callback func(rows []any, name []string, ty []types.ConnPoolColType) error) error {
	now := time.Now()
	_, err := c.pExtension.Use(func(data types.Conn) (retWrapper, error) {
		return retWrapper{}, data.RunFetch(ctx, arg, callback)
	})
	epel := time.Since(now).Seconds()
	if c.cmdMetric != nil {
		queryHash := fmt.Sprintf("%x",
			crc32.ChecksumIEEE(unsafe.Slice(unsafe.StringData(arg.Query), len(arg.Query))))

		c.cmdMetric.Assignment(c.ident, queryHash, types.CmdMetricData{
			LastCall: now.Unix(),
			Cmd:      c.truncateCmd(arg.Query, 1024),
			Epel:     epel,
		})
	}

	return err
}

func (c *connPool) GetConfig() types.ConnConfig {
	return c.conf
}

func (c *connPool) Close() error {
	return c.pExtension.Close()
}
