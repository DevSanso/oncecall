package connection

import (
	"context"
	"database/sql"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"oncecall/utils/generic"
	"slices"
	"strings"
)

type stdSqlConn struct {
	conn *sql.Conn
}

func NewStdSqlConn(conn *sql.Conn) types.Conn {
	return &stdSqlConn{conn: conn}
}

func (*stdSqlConn) isTypeText(t string) bool {
	li := []string{
		"VARCHAR",
		"TEXT",
		"STRING",
		"VARCHAR",
		"BPCHAR",
	}
	uppr := strings.ToUpper(t)

	for _, chkT := range li {
		chk := strings.Contains(uppr, chkT)
		if chk {
			return true
		}
	}
	return false
}

func (*stdSqlConn) isTypeBigInt(t string) bool {
	li := []string{
		"INT8",
		"BIGINT",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (*stdSqlConn) isTypeSInt(t string) bool {
	li := []string{
		"INT",
		"INT2",
		"INT4",
		"INTEGER",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (*stdSqlConn) isTypeDouble(t string) bool {
	li := []string{
		"DOUBLE",
		"FLOAT",
		"FLOAT4",
		"FLOAT8",
		"NUMERIC",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (*stdSqlConn) isTypeBytes(t string) bool {
	li := []string{
		"BLOB",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (s *stdSqlConn) RunExecute(ctx context.Context, arg *types.ExecArgs) error {
	conn := s.conn

	if !arg.IsTransaction {
		tx, txErr := conn.BeginTx(ctx, nil)
		if txErr != nil {
			return errgen.ErrG.NewError(txErr, "exec tx failed, query:%s", arg.Query)
		}
		var isNotErr = true

		defer func() {
			if isNotErr {
				_ = tx.Commit()
			} else {
				_ = tx.Rollback()
			}
		}()

		if arg.Args != nil {
			for _, param := range arg.Args {
				_, retErr := tx.ExecContext(ctx, arg.Query, param...)

				if retErr != nil {
					isNotErr = false
					return errgen.ErrG.NewError(retErr, "exec sql failed query:%s", arg.Query)
				}
			}
		} else {
			_, retErr := tx.ExecContext(ctx, arg.Query)

			if retErr != nil {
				isNotErr = false
				return errgen.ErrG.NewError(retErr, "exec sql(no args) failed, query:%s", arg.Query)
			}
		}
	} else {
		if arg.Args != nil {
			for _, param := range arg.Args {
				_, retErr := conn.ExecContext(ctx, arg.Query, param...)

				if retErr != nil {
					return errgen.ErrG.NewError(retErr, "exec sql failed, query:%s", arg.Query)
				}
			}
		} else {
			_, retErr := conn.ExecContext(ctx, arg.Query)

			if retErr != nil {
				return errgen.ErrG.NewError(retErr, "exec sql(no args) failed, query:%s", arg.Query)
			}
		}
	}

	return nil
}

func (s *stdSqlConn) preloadRunQuery(ctx context.Context, arg *types.QueryArgs) (sqlR *sql.Rows, colType []types.ConnPoolColType, colName []string, err error) {
	conn := s.conn

	var r *sql.Rows = nil
	if arg.Args != nil && len(arg.Args) > 0 {
		param := arg.Args
		var retErr error
		r, retErr = conn.QueryContext(ctx, arg.Query, param...)
		if retErr != nil {
			return nil, nil, nil, errgen.ErrG.NewError(retErr, "exec sql query failed")
		}
	} else {
		var retErr error
		r, retErr = conn.QueryContext(ctx, arg.Query)

		if retErr != nil {
			return nil, nil, nil, errgen.ErrG.NewError(retErr, "exec sql(no args) query failed")
		}
	}

	cType, colErr := r.ColumnTypes()
	if colErr != nil {
		r.Close()
		return nil, nil, nil, errgen.ErrG.NewError(colErr, "can't get column type")
	}

	tyBuf := make([]types.ConnPoolColType, len(cType))
	name := make([]string, len(cType))

	for cIdx := range cType {
		dType := cType[cIdx].DatabaseTypeName()
		if s.isTypeDouble(dType) {
			tyBuf[cIdx] = types.ConnPoolColTypeFloat64
		} else if s.isTypeSInt(dType) {
			tyBuf[cIdx] = types.ConnPoolColTypeInt
		} else if s.isTypeBigInt(dType) {
			tyBuf[cIdx] = types.ConnPoolColTypeBigInt
		} else if s.isTypeText(dType) {
			tyBuf[cIdx] = types.ConnPoolColTypeText
		} else if s.isTypeBytes(dType) {
			tyBuf[cIdx] = types.ConnPoolColTypeBytes
		} else {
			r.Close()
			return nil, nil, nil, errgen.ErrG.NewError(nil, "not support type,type:%s", dType)
		}

		name[cIdx] = cType[cIdx].Name()
	}

	return r, tyBuf, name, nil
}

func (s *stdSqlConn) RunFetch(ctx context.Context, arg *types.FetchArgs, callback func(rows []any, name []string, ty []types.ConnPoolColType) error) error {
	r, tyBuf, colName, preloadErr := s.preloadRunQuery(ctx, &types.QueryArgs{
		Query: arg.Query,
		Args:  arg.Args,
	})

	if preloadErr != nil {
		return errgen.ErrG.NewError(preloadErr, "query run error")
	}
	defer r.Close()

	rowD := make([]any, len(tyBuf))
	for idx := range len(tyBuf) {
		if tyBuf[idx] == types.ConnPoolColTypeFloat64 {
			rowD[idx] = 0.0
		} else if tyBuf[idx] == types.ConnPoolColTypeInt {
			rowD[idx] = int(0)
		} else if tyBuf[idx] == types.ConnPoolColTypeBigInt {
			rowD[idx] = int64(0)
		} else if tyBuf[idx] == types.ConnPoolColTypeText {
			rowD[idx] = ""
		} else if tyBuf[idx] == types.ConnPoolColTypeBytes {
			rowD[idx] = sql.RawBytes{}
		} else {
			return errgen.ErrG.NewError(nil, "not support type,type:%s", tyBuf[idx])
		}
	}
	retP := make([]any, len(tyBuf))
	for idx := range len(tyBuf) {
		retP[idx] = &rowD[idx]
	}

	for r.Next() {
		if scanErr := r.Scan(retP...); scanErr != nil {
			for idx := range retP {
				retP[idx] = nil
			}
			return errgen.ErrG.NewError(scanErr, "exec sql scan failed,")
		}

		if err := callback(rowD, colName, tyBuf); err != nil {
			return errgen.ErrG.NewError(err, "exec sql callback func failed")
		}
	}

	return nil
}

func (s *stdSqlConn) RunQuery(ctx context.Context, arg *types.QueryArgs) (rows [][]any, name []string, ty []types.ConnPoolColType, err error) {

	if arg.IsTransaction {
		return nil, nil, nil, errgen.ErrG.NewError(nil, "exec sql transcation not support")
	}

	r, tyBuf, colName, preloadErr := s.preloadRunQuery(ctx, arg)
	if preloadErr != nil {
		return nil, nil, nil, errgen.ErrG.NewError(preloadErr, "query run error")
	}
	defer r.Close()

	ret := make([][]any, 0, 10)
	for r.Next() {
		rowD := make([]any, len(tyBuf))

		for idx := range len(tyBuf) {

			if tyBuf[idx] == types.ConnPoolColTypeFloat64 {
				rowD[idx] = 0.0
			} else if tyBuf[idx] == types.ConnPoolColTypeInt {
				rowD[idx] = int(0)
			} else if tyBuf[idx] == types.ConnPoolColTypeBigInt {
				rowD[idx] = int64(0)
			} else if tyBuf[idx] == types.ConnPoolColTypeText {
				rowD[idx] = ""
			} else if tyBuf[idx] == types.ConnPoolColTypeBytes {
				rowD[idx] = sql.RawBytes{}
			} else {
				return nil, nil, nil, errgen.ErrG.NewError(nil, "not support type,type:%s", tyBuf[idx])
			}
		}

		retP := make([]any, len(tyBuf))
		for idx := range len(tyBuf) {
			retP[idx] = &rowD[idx]
		}

		if scanErr := r.Scan(retP...); scanErr != nil {
			for idx := range retP {
				retP[idx] = nil
			}
			return nil, nil, nil, errgen.ErrG.NewError(scanErr, "exec sql scan failed,")
		}
		ret = generic.FixAppend(ret, rowD, 1000)
	}
	return ret, colName, tyBuf, nil
}

func (s *stdSqlConn) Close() error {
	return s.conn.Close()
}
