package kingbase

import (
	"errors"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
)

func TestParseVersion(t *testing.T) {
	for _, test := range []struct{ banner, catalog, own string }{
		{"KingbaseES V008R006C009B0014 on x86_64", "12.1", "8.6.9.14"},
		{"KingbaseES V009R003C018B0003 on x86_64", "12.1", "9.3.18.3"},
	} {
		set, err := parseVersion([]string{test.banner, test.catalog})
		if err != nil {
			t.Fatal(err)
		}
		if set.Main().Compare(dbmeta.ParseVersion(test.catalog)) != 0 {
			t.Fatalf("catalog version: %v", set.Main())
		}
		if set.Get(Release).Compare(dbmeta.ParseVersion(test.own)) != 0 {
			t.Fatalf("product version: %v", set.Get(Release))
		}
		if !strings.HasPrefix(set.String(), "KingbaseES V") {
			t.Fatal(set)
		}
	}
}

func TestBadVersion(t *testing.T) {
	for _, cols := range [][]string{nil, {"KingbaseES V008R006C009B0014"}, {"PostgreSQL 12.1", "12.1"}, {"KingbaseES V008R006C009B0014", "unknown"}} {
		if _, err := parseVersion(cols); !errors.Is(err, dbmeta.ErrInvalidVersion) {
			t.Fatalf("expected an invalid version, got %v", err)
		}
	}
}

func TestSystemSchemas(t *testing.T) {
	versions, err := parseVersion([]string{"KingbaseES V008R006C009B0014", "12.1"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := dbmeta.New(dbmeta.Kingbase, versions)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []dbmeta.AnyQuery{dbmeta.Tables, dbmeta.Schemas} {
		query, _, err := q.Build(m, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"sys_catalog", "sysaudit", "sysmac", "information_schema"} {
			if !strings.Contains(query, "'"+name+"'") {
				t.Errorf("%s does not filter %s", q.Name(), name)
			}
		}
	}
}
