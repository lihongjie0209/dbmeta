package test

import (
	"database/sql"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xo/dbmeta/dump"

	_ "dm"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/models/dameng"
	dmfixture "github.com/xo/dbmeta/models/dameng/fixture"
)

func openDameng(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("DBMETA_DM")
	if dsn == "" {
		t.Skip("set DBMETA_DM to test DM Database Server")
	}
	db, err := sql.Open("dm", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.PingContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	return db
}

func setupDameng(t *testing.T, db *sql.DB) *dbmeta.Meta {
	t.Helper()
	versions, err := dbmeta.Dameng.Version(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	down, err := dmfixture.Everything.ResolveTeardown(versions)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range down {
		_, _ = db.ExecContext(t.Context(), step.Query)
	}
	up, err := dmfixture.Everything.ResolveSetup(versions)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range up {
		if !step.Skipped {
			if _, err := db.ExecContext(t.Context(), step.Query); err != nil {
				t.Fatalf("%s: %v\n%s", step.Name, err, step.Query)
			}
		}
	}
	t.Cleanup(func() {
		for _, step := range down {
			_, _ = db.ExecContext(t.Context(), step.Query)
		}
	})
	m, err := dbmeta.New(dbmeta.Dameng, versions)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDamengCatalog(t *testing.T) {
	db := openDameng(t)
	m := setupDameng(t, db)
	scanEveryQuery(t, m, db)
	scanEveryQueryWith(t, m, db, false)
}

func TestDamengVersion(t *testing.T) {
	db := openDameng(t)
	versions, err := dbmeta.Dameng.Version(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if versions.Get("").Unknown || !strings.Contains(versions.String(), "DM Database Server") {
		t.Fatalf("invalid version: %s", versions)
	}
	t.Log(versions)
}

func TestDamengOrdinaryCatalog(t *testing.T) {
	dsn := os.Getenv("DBMETA_DM_USER")
	if dsn == "" {
		t.Skip("set DBMETA_DM_USER to test an ordinary DM login")
	}
	db, err := sql.Open("dm", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	versions, err := dbmeta.Dameng.Version(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	m, err := dbmeta.New(dbmeta.Dameng, versions)
	if err != nil {
		t.Fatal(err)
	}
	var schema string
	if err := db.QueryRowContext(t.Context(), `SELECT SYS_CONTEXT('USERENV','CURRENT_SCHEMA')`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	args := map[string]any{"schema": schema}
	checkDamengQuery(t, dbmeta.Schemas, m, db, args)
	checkDamengQuery(t, dbmeta.Tables, m, db, args)
	checkDamengQuery(t, dbmeta.Columns, m, db, args)
	checkDamengQuery(t, dbmeta.Indexes, m, db, args)
	checkDamengQuery(t, dbmeta.Roles, m, db, nil)
	checkDamengQuery(t, dbmeta.Source, m, db, args)
}

func checkDamengQuery[T any](t *testing.T, q *dbmeta.Query[T], m *dbmeta.Meta, db *sql.DB, args map[string]any) {
	t.Helper()
	params, err := q.Params(m)
	if err != nil {
		t.Fatal(err)
	}
	selected := map[string]any{}
	for _, p := range params {
		if v, ok := args[p.Name]; ok {
			selected[p.Name] = v
		}
	}
	for _, err := range q.All(t.Context(), m, db, selected) {
		if err != nil {
			t.Fatalf("%s: %v", q.Name(), err)
		}
	}
}

func TestDamengIdentityProperties(t *testing.T) {
	db := openDameng(t)
	m := setupDameng(t, db)
	var found bool
	for c, err := range dbmeta.Columns.All(t.Context(), m, db, map[string]any{"schema": "DBMETA_FIXTURE", "parent": "IDENTITY_VALUES", "name": "ID"}) {
		if err != nil {
			t.Fatal(err)
		}
		found = true
		if c.Identity.V != "by default" || c.IdentityStart.V != "10" || c.IdentityIncrement.V != "5" {
			t.Fatalf("identity properties: %+v", c)
		}
	}
	if !found {
		t.Fatal("identity column not found")
	}
}

func TestDamengFloatPrecision(t *testing.T) {
	db := openDameng(t)
	m := setupDameng(t, db)
	for c, err := range dbmeta.Columns.All(t.Context(), m, db, map[string]any{"schema": "DBMETA_FIXTURE", "parent": "IDENTITY_VALUES", "name": "PRECISE"}) {
		if err != nil {
			t.Fatal(err)
		}
		typ, err := dump.ParseType(dbmeta.Dameng, c.DataType)
		if err != nil || typ.Kind != dump.Float || typ.Bits != 64 {
			t.Fatalf("native float type: %+v, %v", typ, err)
		}
	}
	var value float64
	if err := db.QueryRowContext(t.Context(), `SELECT precise FROM dbmeta_fixture.identity_values`).Scan(&value); err != nil {
		t.Fatal(err)
	}
	if math.Abs(value-1.23456789012345) > 1e-14 {
		t.Fatalf("native float value: %.17g", value)
	}
}

func TestDamengQuotedIdentity(t *testing.T) {
	db := openDameng(t)
	m := setupDameng(t, db)
	var found bool
	for c, err := range dbmeta.Columns.All(t.Context(), m, db, map[string]any{"schema": "DBMETA_FIXTURE", "parent": "Mixed Case.Table", "name": "Identity Id"}) {
		if err != nil {
			t.Fatal(err)
		}
		found = true
		if c.IdentityStart.V != "20" || c.IdentityIncrement.V != "7" {
			t.Fatalf("quoted identity properties: %+v", c)
		}
	}
	if !found {
		t.Fatal("quoted identity column not found")
	}
}

func TestDamengIdentityFunctionNameGrammar(t *testing.T) {
	db := openDameng(t)
	m := setupDameng(t, db)
	for name, want := range map[string]string{`Quote"Name`: "30", `Dot.Quote"Name`: ""} {
		var found bool
		for c, err := range dbmeta.Columns.All(t.Context(), m, db, map[string]any{"schema": "DBMETA_FIXTURE", "parent": name, "name": "id"}) {
			if err != nil {
				t.Fatal(err)
			}
			found = true
			if c.IdentityStart.V != want {
				t.Fatalf("%s: identity seed is %q", name, c.IdentityStart.V)
			}
			if want == "" && (c.IdentityStart.Valid || c.IdentityIncrement.Valid) {
				t.Fatalf("%s: unsupported identity properties are present", name)
			}
		}
		if !found {
			t.Fatalf("%s: identity column not found", name)
		}
	}
}

func TestDamengSourceRoundTrip(t *testing.T) {
	db := openDameng(t)
	versions, err := dbmeta.Dameng.Version(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	m, err := dbmeta.New(dbmeta.Dameng, versions)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("DM_SOURCE_%d", time.Now().UnixNano())
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	run := func(query string) {
		t.Helper()
		if _, err := conn.ExecContext(t.Context(), query); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	run("CREATE SCHEMA " + schema)
	defer func() {
		_, _ = conn.ExecContext(t.Context(), "SET SCHEMA SYSDBA")
		_, _ = conn.ExecContext(t.Context(), "DROP SCHEMA "+schema+" CASCADE")
	}()
	for _, query := range []string{
		"CREATE TABLE " + schema + ".book (book_id INTEGER PRIMARY KEY,title VARCHAR(100))",
		"CREATE TABLE " + schema + ".touch_log (book_id INTEGER)",
		"CREATE FUNCTION " + schema + ".shout(word IN VARCHAR2) RETURN VARCHAR2 IS BEGIN RETURN UPPER(word); END;",
		"CREATE PROCEDURE " + schema + ".addup(a IN NUMBER,b IN NUMBER,total OUT NUMBER) IS BEGIN total:=a+b; END;",
		"CREATE TRIGGER " + schema + ".book_touch AFTER UPDATE ON " + schema + ".book FOR EACH ROW BEGIN INSERT INTO " + schema + ".touch_log(book_id) VALUES(:NEW.book_id); END;",
	} {
		run(query)
	}
	args := map[string]any{"schema": schema}
	var lines int
	for line, err := range dbmeta.Source.All(t.Context(), m, db, args) {
		if err != nil {
			t.Fatal(err)
		}
		if line.Line != 1 || strings.HasPrefix(strings.ToUpper(strings.TrimSpace(line.Text)), "CREATE ") {
			t.Fatalf("native source line: %+v", line)
		}
		lines++
	}
	if lines != 3 {
		t.Fatalf("native source statements: %d", lines)
	}
	for f, err := range dbmeta.Functions.All(t.Context(), m, db, args) {
		if err != nil {
			t.Fatal(err)
		}
		if !f.Definition.Valid || !strings.HasPrefix(strings.ToUpper(f.Definition.V), "CREATE OR REPLACE") {
			t.Fatalf("native routine definition: %+v", f)
		}
	}
	snapshot, err := dump.Read(t.Context(), m, db, dump.Filter{Schemas: []string{schema}})
	if err != nil {
		t.Fatal(err)
	}
	var statements []dump.Statement
	var routines, triggers int
	for statement, err := range dump.Script(snapshot, dbmeta.Dameng, dump.Policy{}) {
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToUpper(statement.SQL), "CREATE OR REPLACE FUNCTION") || strings.Contains(strings.ToUpper(statement.SQL), "CREATE OR REPLACE PROCEDURE") {
			routines++
		}
		if strings.Contains(strings.ToUpper(statement.SQL), "CREATE OR REPLACE TRIGGER") {
			triggers++
		}
		statements = append(statements, statement)
	}
	if routines != 2 || triggers != 1 {
		t.Fatalf("native source dump: %d routines and %d triggers", routines, triggers)
	}
	run("DROP SCHEMA " + schema + " CASCADE")
	for _, statement := range statements {
		if statement.SQL != "" {
			run(statement.SQL)
		}
	}
	var shouted string
	if err := conn.QueryRowContext(t.Context(), "SELECT "+schema+".shout('native')").Scan(&shouted); err != nil {
		t.Fatal(err)
	}
	if shouted != "NATIVE" {
		t.Fatalf("restored function: %s", shouted)
	}
	run("DECLARE total NUMBER; BEGIN " + schema + ".addup(2,3,total); INSERT INTO " + schema + ".touch_log(book_id) VALUES(total); END;")
	var sum int64
	if err := conn.QueryRowContext(t.Context(), "SELECT MAX(book_id) FROM "+schema+".touch_log").Scan(&sum); err != nil {
		t.Fatal(err)
	}
	if sum != 5 {
		t.Fatalf("restored procedure: %d", sum)
	}
	run("INSERT INTO " + schema + ".book(book_id,title) VALUES(1,'before')")
	run("UPDATE " + schema + ".book SET title='after' WHERE book_id=1")
	var touched int
	if err := conn.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM "+schema+".touch_log WHERE book_id=1").Scan(&touched); err != nil {
		t.Fatal(err)
	}
	if touched != 1 {
		t.Fatalf("restored trigger: %d rows", touched)
	}
}
