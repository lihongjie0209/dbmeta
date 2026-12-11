package test

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "kingbase.com/gokb"

	"github.com/xo/dbmeta"
	_ "github.com/xo/dbmeta/models/kingbase"
	kbfixture "github.com/xo/dbmeta/models/kingbase/fixture"
)

func openKingbase(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("DBMETA_KINGBASE")
	if dsn == "" {
		t.Skip("set DBMETA_KINGBASE to test KingbaseES")
	}
	db, err := sql.Open("kingbase", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.PingContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	return db
}

func setupKingbase(t *testing.T, db *sql.DB) *dbmeta.Meta {
	t.Helper()
	versions, err := dbmeta.Kingbase.Version(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	down, err := kbfixture.Everything.ResolveTeardown(versions)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range down {
		_, _ = db.ExecContext(t.Context(), step.Query)
	}
	up, err := kbfixture.Everything.ResolveSetup(versions)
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
	m, err := dbmeta.New(dbmeta.Kingbase, versions)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestKingbaseCatalog(t *testing.T) {
	db := openKingbase(t)
	m := setupKingbase(t, db)
	scanEveryQuery(t, m, db)
	scanEveryQueryWith(t, m, db, false)
}

func TestKingbaseVersion(t *testing.T) {
	db := openKingbase(t)
	versions, err := dbmeta.Kingbase.Version(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	if versions.Get("kingbase").Unknown || !strings.Contains(versions.String(), "KingbaseES") {
		t.Fatalf("invalid version: %s", versions)
	}
	t.Log(versions)
}
