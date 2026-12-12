package dameng

import (
	"errors"
	"testing"

	"github.com/xo/dbmeta"
	"github.com/xo/dbmeta/dump"
)

func TestVersionRejectsOtherProducts(t *testing.T) {
	for _, cols := range [][]string{nil, {"Oracle Database", "8.1"}, {"DM Database Server 64 V8"}} {
		if _, err := parseVersion(cols); !errors.Is(err, dbmeta.ErrInvalidVersion) {
			t.Fatalf("unexpected version result: %v", err)
		}
	}
}

func TestNativeTypes(t *testing.T) {
	for raw, want := range map[string]dump.Kind{"INTEGER": dump.Integer, "BIGINT": dump.Integer, "DECIMAL(18,2)": dump.Decimal, "VARBINARY(16)": dump.Binary, "DATE": dump.Date, "DATETIME": dump.LocalTimestamp, "CLOB": dump.String} {
		got, err := dump.ParseType(dbmeta.Dameng, raw)
		if err != nil || got.Kind != want {
			t.Errorf("%s: got %s, %v", raw, got.Kind, err)
		}
	}
}

func TestFloatPrecision(t *testing.T) {
	for text, bits := range map[string]int{"FLOAT": 64, "FLOAT(53)": 64, "FLOAT(24)": 32, "REAL": 32} {
		got, err := dump.ParseType(dbmeta.Dameng, text)
		if err != nil || got.Kind != dump.Float || got.Bits != bits {
			t.Errorf("%s: got %+v, %v", text, got, err)
		}
	}
}

func TestIdentityDefinitionPreservesSeedAndIncrement(t *testing.T) {
	c := dump.Column{Name: "id", Identity: "by default", IdentityStart: "10", IdentityIncrement: "5"}
	text := column(c, "INTEGER", func(s string) string { return `"` + s + `"` }, func(s string) string { return `'` + s + `'` })
	if text != `"id" INTEGER IDENTITY(10,5) NOT NULL` {
		t.Fatalf("identity definition: %s", text)
	}
}

func TestNativeConstraintNames(t *testing.T) {
	for name, want := range map[string]string{"CONS134218806": "", "named_pk": "named_pk", "CONS12": "CONS12"} {
		if got := constraintName(name); got != want {
			t.Errorf("%s: got %s", name, got)
		}
	}
}

func TestNativeDumpRefusesUnknownIdentityProperties(t *testing.T) {
	s := &dump.Snapshot{Version: dump.SnapshotVersion, Dialect: "dm", Schemas: []dump.Schema{{Name: "app", Tables: []dump.Table{{Name: "items", Columns: []dump.Column{{Name: "id", Type: dump.Type{Kind: dump.Integer, Bits: 32, Raw: "INTEGER"}, Identity: "by default"}}}}}}}
	var got error
	for _, err := range dump.Script(s, dbmeta.Dameng, dump.Policy{}) {
		if err != nil {
			got = err
			break
		}
	}
	if !errors.Is(got, dump.ErrNoEquivalent) {
		t.Fatalf("native identity refusal: %v", got)
	}
}

func TestSourceBodyOnlyRemovesTheLeadingCreate(t *testing.T) {
	text := "  create OR   replace FUNCTION app.f RETURN VARCHAR IS BEGIN RETURN 'CREATE OR REPLACE x'; END;"
	want := "FUNCTION app.f RETURN VARCHAR IS BEGIN RETURN 'CREATE OR REPLACE x'; END;"
	if got := sourceBody(text); got != want {
		t.Fatalf("source body: %s", got)
	}
}
