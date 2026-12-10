package connection

import (
	"context"
	"oncecall/connpool/types"
	"oncecall/errgen"
	"strings"
	"sync"

	"oncecall/connpool/internal/ffi"
)

type odbcConn struct {
	mu     sync.Mutex
	raw    *ffi.ODBCFfi
	closed bool
}

func NewOdbcConn(raw *ffi.ODBCFfi) types.Conn {
	return &odbcConn{raw: raw}
}

func (c *odbcConn) RunExecute(ctx context.Context, arg *types.ExecArgs) error {
	if arg == nil {
		return errgen.ErrG.NewError(nil, "ODBC execute arguments are nil")
	}
	if strings.TrimSpace(arg.Query) == "" {
		return errgen.ErrG.NewError(nil, "ODBC execute query is empty")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed || c.raw == nil {
		return errgen.ErrG.NewError(nil, "ODBC connection is closed")
	}
	if err := ctx.Err(); err != nil {
		return errgen.ErrG.NewError(err, "ODBC execute canceled")
	}

	if arg.IsTransaction {
		if err := c.raw.SetAutocommit(false); err != nil {
			return errgen.ErrG.NewError(err, "ODBC begin transaction failed")
		}
	}

	sets := arg.Args
	if len(sets) == 0 {
		sets = [][]any{nil}
	}

	var execErr error
	for _, params := range sets {
		if err := ctx.Err(); err != nil {
			execErr = err
			break
		}
		if err := c.raw.Execute(arg.Query, params); err != nil {
			execErr = err
			break
		}
	}

	if arg.IsTransaction {
		if execErr != nil {
			if err := c.raw.EndTransaction(false); err != nil {
				execErr = errgen.ErrG.NewError(
					err,
					"ODBC rollback failed after execution error: %v",
					execErr,
				)
			}
		} else if err := c.raw.EndTransaction(true); err != nil {
			execErr = errgen.ErrG.NewError(err, "ODBC commit failed")
		}

		if err := c.raw.SetAutocommit(true); err != nil {
			return errgen.ErrG.NewError(err, "ODBC restore autocommit failed")
		}
	}

	if execErr != nil {
		return errgen.ErrG.NewError(execErr, "ODBC execute failed")
	}
	return nil
}

func (c *odbcConn) RunFetch(ctx context.Context, arg *types.FetchArgs, callback func(rows []any, name []string, ty []types.ConnPoolColType) error) error {
	if arg == nil {
		return errgen.ErrG.NewError(nil, "ODBC query arguments are nil")
	}
	if strings.TrimSpace(arg.Query) == "" {
		return errgen.ErrG.NewError(nil, "ODBC query is empty")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed || c.raw == nil {
		return errgen.ErrG.NewError(nil, "ODBC connection is closed")
	}
	if err := ctx.Err(); err != nil {
		return errgen.ErrG.NewError(err, "ODBC query canceled")
	}

	sets := arg.Args
	if len(sets) == 0 {
		sets = nil
	}

	err := c.raw.Fetch(arg.Query, sets, callback)
	if err != nil {
		return errgen.ErrG.NewError(err, "ODBC query fetch failed")
	}

	if err := ctx.Err(); err != nil {
		return errgen.ErrG.NewError(err, "ODBC query fetch canceled after execution")
	}

	return nil	
}

func (c *odbcConn) RunQuery(
	ctx context.Context,
	arg *types.QueryArgs,
) ([][]any, []string, []types.ConnPoolColType, error) {
	if arg == nil {
		return nil, nil, nil, errgen.ErrG.NewError(nil, "ODBC query arguments are nil")
	}
	if strings.TrimSpace(arg.Query) == "" {
		return nil, nil, nil, errgen.ErrG.NewError(nil, "ODBC query is empty")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed || c.raw == nil {
		return nil, nil, nil, errgen.ErrG.NewError(nil, "ODBC connection is closed")
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, nil, errgen.ErrG.NewError(err, "ODBC query canceled")
	}

	sets := arg.Args
	if len(sets) == 0 {
		sets = nil
	}

	rows, names, ty, err := c.raw.Query(arg.Query, sets)
	if err != nil {
		return nil, nil, nil, errgen.ErrG.NewError(err, "ODBC query failed")
	}

	if err := ctx.Err(); err != nil {
		return nil, nil, nil, errgen.ErrG.NewError(err, "ODBC query canceled after execution")
	}

	return rows, names, ty, nil
}

func (c *odbcConn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}
	c.closed = true

	if c.raw == nil {
		return nil
	}

	err := c.raw.Close()
	c.raw = nil

	if err != nil {
		return errgen.ErrG.NewError(err, "ODBC connection close failed")
	}
	return nil
}
