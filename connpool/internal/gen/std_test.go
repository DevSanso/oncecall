package gen

import (
	"context"
	"fmt"
	"math/rand"
	"oncecall/extension/log"
	"oncecall/utils/generic"
	"strconv"
	"strings"
	"testing"
	"time"

	"oncecall/connpool/types"
)

const testTable = "std_sql_conn_test"

func setupTestDB(t *testing.T) types.Conn {

	generator, genErr := NewStdGenerator(types.ConnConfig{
		DBType:    "postgres",
		Name:      "postgres",
		Server:    "127.0.0.1",
		Id:        "postgres",
		Password:  "postgres",
		MaxConn:   100,
		OptionMap: nil,
	}, &log.NoLogLoggerExtension{})

	if genErr != nil {
		t.Fatal(genErr)
	}

	conn, connErr := generator.Gen(context.Background(), &log.NoLogLoggerExtension{})
	if connErr != nil {
		t.Fatal(connErr)
	}

	t.Helper()

	err := conn.RunExecute(context.Background(), &types.ExecArgs{
		Query: fmt.Sprintf(
			"DROP TABLE IF EXISTS %s", testTable,
		),
		Args:          nil,
		IsTransaction: false,
	})

	if err != nil {
		conn.Close()
		t.Fatalf("DROP TABLE failed: %v", err)
	}

	err = conn.RunExecute(context.Background(), &types.ExecArgs{
		Query: fmt.Sprintf(
			`
			CREATE TABLE %s (
				id BIGINT PRIMARY KEY,
				name VARCHAR(100) NOT NULL,
				score INTEGER NOT NULL
			)
		`, testTable,
		),
		Args:          nil,
		IsTransaction: false,
	})

	if err != nil {
		conn.Close()
		t.Fatalf("CREATE TABLE failed: %v", err)
	}

	return conn
}

func TestNewStdSqlConn(t *testing.T) {
	conn := setupTestDB(t)

	if conn == nil {
		t.Fatal("expected non-nil connection")
	}
}

func TestStdSqlConnInsert(t *testing.T) {
	conn := setupTestDB(t)
	ctx := context.Background()

	err := conn.RunExecute(ctx, &types.ExecArgs{
		Query: fmt.Sprintf(`
			INSERT INTO %s (id, name, score)
			VALUES ($1, $2, $3)
		`, testTable),
		Args: [][]any{
			{1, "user1", 100},
		},
	})

	if err != nil {
		t.Fatalf("INSERT failed: %v", err)
	}
}

func TestStdSqlConnSelect(t *testing.T) {
	conn := setupTestDB(t)
	ctx := context.Background()

	err := conn.RunExecute(ctx, &types.ExecArgs{
		Query: fmt.Sprintf(`
			INSERT INTO %s (id, name, score)
			VALUES ($1, $2, $3)
		`, testTable),
		Args: [][]any{
			{1, "user1", 100},
			{2, "user2", 200},
		},
	})
	if err != nil {
		t.Fatalf("INSERT failed: %v", err)
	}

	rows, names, _, err := conn.RunQuery(ctx, &types.QueryArgs{
		Query: fmt.Sprintf(`
			SELECT id, name, score
			FROM %s
			ORDER BY id
		`, testTable),
	})
	if err != nil {
		t.Fatalf("SELECT failed: %v", err)
	}

	expectedNames := []string{"id", "name", "score"}

	if len(names) != len(expectedNames) {
		t.Fatalf("expected 3 columns, got %d", len(names))
	}

	for i, name := range expectedNames {
		if names[i] != name {
			t.Errorf("expected column %s, got %s", name, names[i])
		}
	}

	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}

	expected := [][]string{
		{"1", "user1", "100"},
		{"2", "user2", "200"},
	}

	for i, row := range rows {
		if len(row) != 3 {
			t.Fatalf("row %d: expected 3 columns, got %d", i, len(row))
		}

		for j, value := range row {
			if fmt.Sprint(value) != expected[i][j] {
				t.Errorf(
					"row %d column %d: expected %s, got %v",
					i, j, expected[i][j], value,
				)
			}
		}
	}
}

func TestStdSqlConnUpdate(t *testing.T) {
	conn := setupTestDB(t)
	ctx := context.Background()

	err := conn.RunExecute(ctx, &types.ExecArgs{
		Query: fmt.Sprintf(`
			INSERT INTO %s (id, name, score)
			VALUES ($1, $2, $3)
		`, testTable),
		Args: [][]any{
			{1, "user1", 100},
		},
	})
	if err != nil {
		t.Fatalf("INSERT failed: %v", err)
	}

	err = conn.RunExecute(ctx, &types.ExecArgs{
		Query: fmt.Sprintf(`
			UPDATE %s
			SET name = $1, score = $2
			WHERE id = $3
		`, testTable),
		Args: [][]any{
			{"updated_user", 300, 1},
		},
	})
	if err != nil {
		t.Fatalf("UPDATE failed: %v", err)
	}

	rows, _, _, err := conn.RunQuery(ctx, &types.QueryArgs{
		Query: fmt.Sprintf(`
			SELECT name, score
			FROM %s
			WHERE id = $1
		`, testTable),
		Args: []any{
			1,
		},
	})
	if err != nil {
		t.Fatalf("SELECT after UPDATE failed: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}

	if fmt.Sprint(rows[0][0]) != "updated_user" {
		t.Errorf("expected updated_user, got %v", rows[0][0])
	}

	if fmt.Sprint(rows[0][1]) != "300" {
		t.Errorf("expected score 300, got %v", rows[0][1])
	}
}

func TestStdSqlConnDelete(t *testing.T) {
	conn := setupTestDB(t)
	ctx := context.Background()

	err := conn.RunExecute(ctx, &types.ExecArgs{
		Query: fmt.Sprintf(`
			INSERT INTO %s (id, name, score)
			VALUES ($1, $2, $3)
		`, testTable),
		Args: [][]any{
			{1, "user1", 100},
		},
	})
	if err != nil {
		t.Fatalf("INSERT failed: %v", err)
	}

	err = conn.RunExecute(ctx, &types.ExecArgs{
		Query: fmt.Sprintf(`
			DELETE FROM %s WHERE id = $1
		`, testTable),
		Args: [][]any{
			{1},
		},
	})
	if err != nil {
		t.Fatalf("DELETE failed: %v", err)
	}

	rows, _, _, err := conn.RunQuery(ctx, &types.QueryArgs{
		Query: fmt.Sprintf(`
			SELECT id FROM %s
		`, testTable),
	})
	if err != nil {
		t.Fatalf("SELECT after DELETE failed: %v", err)
	}

	if len(rows) != 0 {
		t.Errorf("expected 0 rows after DELETE, got %d", len(rows))
	}
}

func TestStdSqlDuckDB(t *testing.T) {
	g, err := NewStdGenerator(types.ConnConfig{
		DBType: "duckdb",
		Name:   ":memory:",
	}, &log.NoLogLoggerExtension{})
	if err != nil {
		t.Fatal(err)
	}
	conn, cErr := g.Gen(context.Background(), &log.NoLogLoggerExtension{})
	if cErr != nil {
		t.Fatal(cErr)
	}
	eErr := conn.RunExecute(context.Background(), &types.ExecArgs{
		Query:         "create schema testing; use testing; create table a(a int); insert into a values(1)",
		IsTransaction: true,
	})
	if eErr != nil {
		t.Fatal(eErr)
	}

	data, _, _, sErr := conn.RunQuery(context.Background(), &types.QueryArgs{
		Query: "use testing; select 1",
	})
	if sErr != nil {
		t.Fatal(sErr)
	}

	if len(data) != 1 {
		t.Fatalf("expected 1 row, got %d", len(data))
	}

	if data[0][0] != int32(1) {
		t.Errorf("expected 1, got %d", data[0][0])
	}
}

func TestDuckdbLongInsertData(t *testing.T) {
	const maxData = 10000
	g, err := NewStdGenerator(types.ConnConfig{
		DBType: "duckdb",
		Name:   ":memory:",
	}, &log.NoLogLoggerExtension{})
	if err != nil {
		t.Fatal(err)
	}
	conn, cErr := g.Gen(context.Background(), &log.NoLogLoggerExtension{})
	if cErr != nil {
		t.Fatal(cErr)
	}

	eErr := conn.RunExecute(context.Background(), &types.ExecArgs{
		Query: `create table data(
			id int, 
			timestamp_data varchar(32), 
			addr varchar(100), 
			rand_int_str varchar(10), 
			hash_val varchar(128),
			rand_int1 varchar(10),
			rand_int2 varchar(10),
			rand_f1 varchar(10),
			rand_f2 varchar(10),
			rand_f3 varchar(10),
			text_data TEXT
			)`,
		IsTransaction: true,
	})
	if eErr != nil {
		t.Fatal(eErr)
	}

	var randomString = func(n int) string {
		const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
		b := make([]byte, n)
		for i := range b {
			b[i] = charset[rand.Intn(len(charset))]
		}
		return string(b)
	}

	var data []any = make([]any, 0, 10000)

	for idx := range maxData {
		timestamp := time.Now().Format(time.RFC1123Z)
		data = generic.FixAppend(data, any(idx), 10000)
		data = generic.FixAppend(data, any(timestamp), 10000)
		data = generic.FixAppend(data, any("localhost"), 10000)
		data = generic.FixAppend(data, any(strconv.Itoa(rand.Int())), 10000)
		data = generic.FixAppend(data, any(randomString(128)), 10000)
		data = generic.FixAppend(data, any(rand.Int()), 10000)
		data = generic.FixAppend(data, any(rand.Int()), 10000)
		data = generic.FixAppend(data, any(rand.Float64()), 10000)
		data = generic.FixAppend(data, any(rand.Float64()), 10000)
		data = generic.FixAppend(data, any(rand.Float64()), 10000)
		data = generic.FixAppend(data, any(randomString(1000)), 10000)
	}

	var bindCreate = func() string {
		template := "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
		var buf strings.Builder

		for idx := range maxData {
			buf.WriteString(template)
			if idx < maxData-1 {
				buf.WriteString(",")
			}
		}

		return buf.String()
	}
	t1 := time.Now()
	execErr := conn.RunExecute(context.Background(), &types.ExecArgs{
		Query: fmt.Sprintf(`
		INSERT INTO data (
	    id,
	    timestamp_data,
	    addr,
	    rand_int_str,
	    hash_val,
	    rand_int1,
	    rand_int2,
	    rand_f1,
	    rand_f2,
	    rand_f3,
	    text_data
			)
			VALUES %s
		`, bindCreate()),
		Args:          [][]any{data},
		IsTransaction: true,
	})
	t2 := time.Now()

	t.Log(fmt.Sprintf("Insert Epel : %f", t2.Sub(t1).Seconds()))

	if execErr != nil {
		t.Fatal(execErr)
	}
}

func TestDuckdbLongSelectFetchData(t *testing.T) {
	const selectQ = `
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
	) AS detail,
								(random() * 100000)::INT AS subid,
	(
		SELECT string_agg(
			substr('ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789',
				   (random() * 62)::INT + 1, 1),
			''
		)
		FROM range(400)
	) AS detail1
FROM range(1000000) t(i)`

	g, err := NewStdGenerator(types.ConnConfig{
		DBType: "duckdb",
		Name:   ":memory:",
	}, &log.NoLogLoggerExtension{})
	if err != nil {
		t.Fatal(err)
	}
	conn, cErr := g.Gen(context.Background(), &log.NoLogLoggerExtension{})
	if cErr != nil {
		t.Fatal(cErr)
	}

	t1 := time.Now()
	data, _, _, serr := conn.RunQuery(context.Background(), &types.QueryArgs{
		Query: selectQ,
	})
	if serr != nil {
		t.Fatal(serr)
	}
	var temp = 0
	for range data {
		temp += 1
	}
	t2 := time.Now()

	t.Log(fmt.Sprintf("All Select : %f", t2.Sub(t1).Seconds()))

	g1, err1 := NewStdGenerator(types.ConnConfig{
		DBType: "duckdb",
		Name:   ":memory:",
	}, &log.NoLogLoggerExtension{})
	if err1 != nil {
		t.Fatal(err1)
	}
	conn1, cErr1 := g1.Gen(context.Background(), &log.NoLogLoggerExtension{})
	if cErr1 != nil {
		t.Fatal(cErr1)
	}
	temp = 0
	t1 = time.Now()
	serr = conn1.RunFetch(context.Background(), &types.FetchArgs{
		Query: selectQ,
	}, func(rows []any, name []string, ty []types.ConnPoolColType) error {
		temp += 1
		return nil
	})
	if serr != nil {
		t.Fatal(serr)
	}
	t2 = time.Now()

	t.Log(fmt.Sprintf("Fetch Select : %f", t2.Sub(t1).Seconds()))
}
