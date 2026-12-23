package connection

import (
	"context"
	"oncecall/connpool/types"
	"oncecall/errgen"

	gocql "github.com/apache/cassandra-gocql-driver/v2"
)

type cassandraConn struct {
	session *gocql.Session
}

func NewCassandraConn(session *gocql.Session) (types.Conn, error) {
	return &cassandraConn{session: session}, nil
}

func (c *cassandraConn) RunExecute(ctx context.Context, arg *types.ExecArgs) error {
	sess := c.session
	var execFn interface {
		ExecContext(ctx context.Context) error
	} = nil

	if arg.IsTransaction {
		batch := sess.Batch(gocql.UnloggedBatch)
		for idx := range arg.Args {
			batch.Query(arg.Query, arg.Args[idx]...)
		}
		execFn = batch
	} else {
		var dummy []any = nil
		if len(arg.Args) > 0 {
			dummy = arg.Args[0]
		} else {
			dummy = []any{}
		}
		execFn = sess.Query(arg.Query, dummy...)
	}

	if execErr := execFn.ExecContext(ctx); execErr != nil {
		return errgen.ErrG.NewError(execErr, "exec failed")
	}
	return nil
}
func (c *cassandraConn) makeRowBuffer(cols []gocql.ColumnInfo) (data []any, err error) {
	data = make([]any, len(cols))

	for i, col := range cols {
		switch col.TypeInfo.Type() {
		case gocql.TypeVarchar, gocql.TypeText:
			data[i] = ""
		case gocql.TypeDouble:
			data[i] = float64(0.0)
		case gocql.TypeBlob:
			data[i] = []byte("")
		case gocql.TypeBigInt:
			data[i] = int64(0)
		case gocql.TypeInt, gocql.TypeSmallInt:
			data[i] = int(0)
		case gocql.TypeFloat:
			data[i] = float32(0.0)
		default:
			return nil, errgen.ErrG.NewError(nil, "not support type:%v", col.TypeInfo.Type())
		}

	}
	return
}

func (c *cassandraConn) makeCols(cols []gocql.ColumnInfo) (name []string, ty []types.ConnPoolColType, err error) {
	colName := make([]string, len(cols))
	colTy := make([]types.ConnPoolColType, len(cols))

	for idx := range cols {
		colName[idx] = cols[idx].Name
		switch cols[idx].TypeInfo.Type() {
		case gocql.TypeVarchar, gocql.TypeText:
			colTy[idx] = types.ConnPoolColTypeText
		case gocql.TypeDouble:
			colTy[idx] = types.ConnPoolColTypeFloat64
		case gocql.TypeBlob:
			colTy[idx] = types.ConnPoolColTypeBytes
		case gocql.TypeBigInt:
			colTy[idx] = types.ConnPoolColTypeBigInt
		case gocql.TypeInt, gocql.TypeSmallInt:
			colTy[idx] = types.ConnPoolColTypeInt
		case gocql.TypeFloat:
			colTy[idx] = types.ConnPoolColTypeFloat32
		default:
			return nil, nil, errgen.ErrG.NewError(nil, "not support type:%v", cols[idx].TypeInfo.Type())
		}
	}

	return colName, colTy, nil
}

func (c *cassandraConn) RunFetch(ctx context.Context, arg *types.FetchArgs, callback func(rows []any, name []string, ty []types.ConnPoolColType) error) error {
	sess := c.session
	var dummy []any = nil
	if len(arg.Args) > 0 {
		dummy = arg.Args
	} else {
		dummy = []any{}
	}

	query := sess.Query(arg.Query, dummy...)
	iter := query.IterContext(ctx)
	defer iter.Close()

	cols := iter.Columns()
	name, ty, colErr := c.makeCols(cols)

	if colErr != nil {
		return errgen.ErrG.NewError(colErr, "col parsing error")
	}
	value, valueErr := c.makeRowBuffer(cols)
	if valueErr != nil {
		return errgen.ErrG.NewError(valueErr, "query cols get buffer failed : ")
	}
	var valuePtr []any = make([]any, len(cols))

	for idx := range value {
		valuePtr[idx] = &value[idx]
	}

	for iter.Scan(valuePtr...) {
		if callbackErr := callback(value, name, ty); callbackErr != nil {
			return errgen.ErrG.NewError(callbackErr, "callback failed")
		}
	}

	return nil
}

func (c *cassandraConn) RunQuery(ctx context.Context, arg *types.QueryArgs) (rows [][]any, name []string, ty []types.ConnPoolColType, err error) {
	sess := c.session

	var dummy []any = nil
	if len(arg.Args) > 0 {
		dummy = arg.Args
	} else {
		dummy = []any{}
	}

	query := sess.Query(arg.Query, dummy...)
	iter := query.IterContext(ctx)
	defer iter.Close()

	cols := iter.Columns()

	name, ty, colErr := c.makeCols(cols)
	if colErr != nil {
		return nil, nil, nil, errgen.ErrG.NewError(colErr, "col parsing error")
	}

	value, valueErr := c.makeRowBuffer(cols)
	if valueErr != nil {
		return nil, nil, nil, errgen.ErrG.NewError(valueErr, "query cols get buffer failed : ")
	}
	var valuePtr []any = make([]any, len(cols))

	for idx := range value {
		valuePtr[idx] = &value[idx]
	}

	retArr := make([][]any, 0, iter.NumRows())
	for iter.Scan(valuePtr...) {
		retArr = append(retArr, value)

		value, valueErr = c.makeRowBuffer(cols)
		if valueErr != nil {
			return nil, nil, nil, errgen.ErrG.NewError(valueErr, "query cols get buffer failed ")
		}

		for idx := range value {
			valuePtr[idx] = &value[idx]
		}
	}

	return retArr, name, nil, nil
}

func (c *cassandraConn) Close() error {
	c.session.Close()
	return nil
}
