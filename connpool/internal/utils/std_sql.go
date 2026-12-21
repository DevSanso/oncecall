package utils

import (
	"fmt"
	"oncecall/connpool/types"
	"oncecall/define"
	"oncecall/errgen"
	"slices"
	"strings"
)

type StdSqlUtils struct{}

func (StdSqlUtils) clickHouseUrl(c *types.ConnConfig) (string, error) {
	if c.OptionMap == nil || len(c.OptionMap) <= 0 {
		return fmt.Sprintf("clickhouse://%s:%s@%s/%s?max_open_conns=%d", c.Id, c.Password, c.Server, c.Name, c.MaxConn), nil
	} else {
		var proto string = "clickhouse"
		var comp string = "none"
		var ssl string = "false"
		var sslSkipVerify string = "false"
		var dialTimeout string = "30s"

		if val, ok := c.OptionMap["protocol"].(string); ok {
			if val != "clickhouse" && val != "http" && val != "https" {
				return "", errgen.ErrG.NewError(nil, "clickHouse not protocal value not in (clickhouse, http, https), val[%s]", val)
			}
			proto = val
		}
		if val, ok := c.OptionMap["compress"].(string); ok {
			comp = val
		}
		if val, ok := c.OptionMap["secure"].(string); ok {
			if val != "true" && val != "false" {
				return "", errgen.ErrG.NewError(nil, "clickHouse not secure value true or false, val[%s]", val)
			}
			ssl = val
		}
		if val, ok := c.OptionMap["skip_verify"].(string); ok {
			if val != "true" && val != "false" {
				return "", errgen.ErrG.NewError(nil, "clickHouse not skip_verify value true or false, val[%s]", val)
			}
			sslSkipVerify = val
		}
		if val, ok := c.OptionMap["dial_timeout"].(string); ok {
			dialTimeout = val
		}

		if proto == "clickhouse" {
			return fmt.Sprintf(`clickhouse://%s:%s@%s/%s?max_open_conns=%d&secure=%s&skip_verify=%s&compress=%s&dial_timeout=%s`,
				c.Id, c.Password, c.Server, c.Name, c.MaxConn, ssl, sslSkipVerify, comp, dialTimeout), nil
		}

		return fmt.Sprintf(`clickhouse://%s:%s@%s/%s?max_open_conns=%d&compress=%s&dial_timeout=%s`,
			c.Id, c.Password, c.Server, c.Name, c.MaxConn, comp, dialTimeout), nil
	}
}

func (su StdSqlUtils) GetConnUrlAndDriver(c *types.ConnConfig) (driver string, url string, e error) {
	switch define.POOLType(c.DBType) {
	case define.SQLITE:
		driver = "sqlite3"
		url = c.Name
	case define.MYSQL:
		driver = "mysql"
		url = fmt.Sprintf("%s:%s@tcp(%s)/%s", c.Id, c.Password, c.Server, c.Name)
	case define.POSTGRES:
		driver = "postgres"
		url = fmt.Sprintf("postgres://%s:%s@%s/%s?application_name=%s&sslmode=disable",
			c.Id, c.Password, c.Server, c.Name, "oncecall")
	case define.SQLSVR:
		driver = "mssql"
		url = fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s; encrypt=disable; app name=%s",
			c.Server, c.Id, c.Password, c.Name, "oncecall")
	case define.SAPHANA:
		driver = "hdb"
		url = fmt.Sprintf("hdb://%s:%s@%s", c.Id, c.Password, c.Server)
	case define.DUCKDB:
		driver = "duckdb"
		url = c.Name
	case define.CLICKHOUSE:
		driver = "clickhouse"
		url, e = su.clickHouseUrl(c)
	default:
		e = errgen.ErrG.NewError(nil, "not supported driver %s", c.DBType)
	}
	return
}

type StdSqlTypeChecker interface {
	IsTypeText(t string) bool
	IsTypeBytes(t string) bool
	IsTypeBigInt(t string) bool
	IsTypeSInt(t string) bool
	IsTypeDouble(t string) bool
	IsTypeFloat(t string) bool
}

type StdSqlDefaultTypeChecker struct{}

func (StdSqlDefaultTypeChecker) IsTypeText(t string) bool {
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

func (StdSqlDefaultTypeChecker) IsTypeBigInt(t string) bool {
	li := []string{
		"INT8",
		"BIGINT",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlDefaultTypeChecker) IsTypeSInt(t string) bool {
	li := []string{
		"INT",
		"INT2",
		"INT4",
		"INTEGER",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlDefaultTypeChecker) IsTypeDouble(t string) bool {
	li := []string{
		"DOUBLE",
		"FLOAT",
		"FLOAT4",
		"FLOAT8",
		"NUMERIC",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlDefaultTypeChecker) IsTypeFloat(t string) bool {
	li := []string{
		"FLOAT",
		"FLOAT4",
		"REAL",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlDefaultTypeChecker) IsTypeBytes(t string) bool {
	li := []string{
		"BLOB",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

var _ StdSqlTypeChecker = StdSqlDefaultTypeChecker{}

type StdSqlClickHouseTypeChecker struct{}

func (StdSqlClickHouseTypeChecker) IsTypeText(t string) bool {
	li := []string{
		"STRING",
		"FIXEDSTRING",
		"VARCHAR",
		"TEXT",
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

func (StdSqlClickHouseTypeChecker) IsTypeBigInt(t string) bool {
	li := []string{
		"INT64",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlClickHouseTypeChecker) IsTypeSInt(t string) bool {
	li := []string{
		"INT32",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlClickHouseTypeChecker) IsTypeDouble(t string) bool {
	li := []string{
		"DOUBLE",
		"FLOAT64",
		"DOUBLE PRECISION",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlClickHouseTypeChecker) IsTypeFloat(t string) bool {
	li := []string{
		"REAL",
		"FLOAT32",
		"SINGLE",
	}

	return slices.Index(li, strings.ToUpper(t)) != -1
}

func (StdSqlClickHouseTypeChecker) IsTypeBytes(t string) bool {
	//same string
	return false
}

var _ StdSqlTypeChecker = StdSqlClickHouseTypeChecker{}
