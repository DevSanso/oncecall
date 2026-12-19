package plan

import (
	"context"
	"fmt"
	"oncecall/connpool"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/errgen"
	"oncecall/extension/log"
	"oncecall/extension/metric"
	"oncecall/utils/generic"
	"strings"
)

type sqlCacheMap struct {
	sqlDB     types.ConnPoolCloser
	colLenMap *generic.SyncMap[generic.Pair[string, int], int]
}

func newSQLCacheMap(ctx context.Context, metricExt metric.MetricExtension[float64], planLogger log.LoggerLogExtension[any]) (sqlCacheMap, error) {
	dbConn, connErr := connpool.NewConnPool(ctx, "cache", types.ConnConfig{DBType: string(define.DUCKDB), Name: ":memory:", MaxConn: 0}, metricExt, planLogger, planLogger, planLogger, nil)
	if connErr != nil {
		return sqlCacheMap{}, connErr
	}

	return sqlCacheMap{dbConn, generic.NewGenericSyncMap[generic.Pair[string, int], int]()}, nil
}

func (p *sqlCacheMap) CreateSchema(schema string) error {

	if err := p.sqlDB.RunExecute(context.Background(), &types.ExecArgs{
		Query:         fmt.Sprintf("CREATE SCHEMA  %s", schema),
		Args:          nil,
		IsTransaction: false,
	}); err != nil {
		return errgen.ErrG.NewError(err, "cache schema create failed")
	}

	return nil
}

func (p *sqlCacheMap) CreateCacheTable(schema string, planIdx int, names []string, colTy []types.ConnPoolColType) error {
	buf := strings.Builder{}
	typeName := ""

	if _, exists := p.colLenMap.Load(generic.Pair[string, int]{schema, planIdx}); exists {
		return nil
	}

	namesMax := len(names)
	for idx := range namesMax {
		switch colTy[idx] {
		case types.ConnPoolColTypeBigInt:
			typeName = "INT8"
		case types.ConnPoolColTypeInt:
			typeName = "INT"
		case types.ConnPoolColTypeBool:
			typeName = "BOOL"
		case types.ConnPoolColTypeBytes:
			typeName = "BLOB"
		case types.ConnPoolColTypeText:
			typeName = "TEXT"
		case types.ConnPoolColTypeFloat32:
			typeName = "FLOAT4"
		case types.ConnPoolColTypeFloat64:
			typeName = "FLOAT8"
		default:
			return nil
		}
		buf.WriteString(fmt.Sprintf("%s %s", names[idx], typeName))
		if idx < namesMax-1 {
			buf.WriteString(", ")
		}
	}

	createSql := fmt.Sprintf("USE %s; CREATE TABLE IF NOT EXISTS plan%d ( %s )", schema, planIdx, buf.String())

	if err := p.sqlDB.RunExecute(context.Background(), &types.ExecArgs{
		Query:         createSql,
		Args:          nil,
		IsTransaction: false,
	}); err != nil {
		return err
	}
	p.colLenMap.Store(generic.Pair[string, int]{schema, planIdx}, namesMax)
	return nil
}

func (p *sqlCacheMap) InsertPlanData(schema string, planIdx int, data [][]any) error {
	if len(data) <= 0 {
		return nil
	}

	planLen, exists := p.colLenMap.Load(generic.Pair[string, int]{schema, planIdx})
	if !exists {
		return nil
	}
	buf := strings.Builder{}

	for idx := range planLen {
		buf.WriteRune('?')
		if idx < planLen-1 {
			buf.WriteRune(',')
		}
	}
	valueParamPos := "(" + buf.String() + ")"
	buf.Reset()

	for idx := range len(data) {
		buf.WriteString(valueParamPos)
		if idx < len(data)-1 {
			buf.WriteRune(',')
		}
	}

	bindData := generic.ArrayFlatten(data)

	insertSQL := fmt.Sprintf("USE %s;INSERT INTO plan%d values %s", schema, planIdx, buf.String())
	if err := p.sqlDB.RunExecute(context.Background(), &types.ExecArgs{
		Query:         insertSQL,
		Args:          [][]any{bindData},
		IsTransaction: true,
	}); err != nil {
		return errgen.ErrG.NewError(err, "cache table insert failed")
	}

	return nil
}

func (p *sqlCacheMap) Close() error {
	return p.sqlDB.Close()
}

func (p *sqlCacheMap) DropSchema(schema string) error {
	err := p.sqlDB.RunExecute(context.Background(), &types.ExecArgs{
		Query:         fmt.Sprintf("DROP SCHEMA %s CASCADE", schema),
		Args:          nil,
		IsTransaction: false,
	})

	if err != nil {
		return errgen.ErrG.NewError(err, "cache table trunc failed")
	}

	p.colLenMap.Range(func(key generic.Pair[string, int], value int) bool {
		if key.First == schema {
			p.colLenMap.Delete(key)
		}
		return true
	})

	return nil
}

func (p *sqlCacheMap) Select(schema string, ctx context.Context, query string, isTran bool) ([][]any, error) {
	data, _, _, dataErr := p.sqlDB.RunQuery(ctx, &types.QueryArgs{
		Query:         fmt.Sprintf("USE %s; %s", schema, query),
		Args:          nil,
		IsTransaction: isTran,
	})
	if dataErr != nil {
		return nil, errgen.ErrG.NewError(dataErr, "cache select failed")
	}
	return data, nil
}
