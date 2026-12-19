package types

import (
	"context"
	"io"
)

type ExecArgs struct {
	Query         string
	Args          [][]any
	IsTransaction bool
}

type CmdMetricData struct {
	LastCall int64
	Cmd      string
	Epel     float64
}

type QueryArgs struct {
	Query         string
	Args          []any
	IsTransaction bool
}

type FetchArgs struct {
	Query string
	Args  []any
}

type ConnConfig struct {
	DBType string `toml:"db_type"`
	Name   string `toml:"name"`

	Server   string `toml:"server"`
	Id       string `toml:"id"`
	Password string `toml:"password"`

	MaxConn   int            `toml:"max_conn"`
	OptionMap map[string]any `toml:"option"`
}

type ConnPoolColType int

const (
	ConnPoolColTypeNotSet                 = 0
	ConnPoolColTypeInt    ConnPoolColType = iota + 100
	ConnPoolColTypeBigInt
	ConnPoolColTypeText
	ConnPoolColTypeFloat64
	ConnPoolColTypeFloat32
	ConnPoolColTypeBytes
	ConnPoolColTypeBool
)

type Conn interface {
	RunExecute(ctx context.Context, arg *ExecArgs) error
	RunQuery(ctx context.Context, arg *QueryArgs) (rows [][]any, name []string, ty []ConnPoolColType, err error)
	RunFetch(ctx context.Context, arg *FetchArgs, callback func(rows []any, name []string, ty []ConnPoolColType) error) error
	io.Closer
}

type ConnPool interface {
	RunExecute(ctx context.Context, arg *ExecArgs) error
	RunQuery(ctx context.Context, arg *QueryArgs) (rows [][]any, name []string, ty []ConnPoolColType, err error)
	RunFetch(ctx context.Context, arg *FetchArgs, callback func(rows []any, name []string, ty []ConnPoolColType) error) error
	GetConfig() ConnConfig
}

type ConnPoolCloser interface {
	ConnPool
	io.Closer
}
