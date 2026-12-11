// Package fixture builds the catalog objects tested on KingbaseES V8.
//
// The statements come from the PostgreSQL fixture. Only statements measured
// on Kingbase are selected. Replication, foreign servers and extensions are
// tested against the system catalog without creating external dependencies.
package fixture

import (
	"github.com/xo/dbmeta"
	pgfixture "github.com/xo/dbmeta/models/postgres/fixture"
)

// Everything builds the core tables and the catalog objects used by the tests.
var Everything = build()

func build() pgfixture.Fixture {
	names := map[string]bool{
		"schema": true, "schema comment": true, "domain": true, "enum type": true,
		"composite type": true, "sequence": true, "sequence comment": true,
		"author table": true, "author comment": true, "author column comment": true,
		"book table": true, "book index": true, "book expression index": true,
		"book covering index": true, "book partial index": true,
		"fixture role": true, "role setting for every database": true,
		"default privilege for every schema": true, "extras table": true,
		"view": true, "materialized view": true, "function": true,
		"function comment": true, "trigger": true, "default privileges table": true,
		"revoked privileges table": true, "revoke": true, "identity column": true,
		"generated column": true, "partitioned table": true, "partition": true,
		"region table": true, "shipment table": true, "routine with parameters": true,
		"author rows": true, "analyze": true,
	}
	for _, name := range []string{
		"scratch table", "scratch storage and statistics", "scratch replica identity index",
		"scratch replica identity", "scratch clustered index", "scratch cluster",
		"scratch deferrable constraint", "leakproof function", "ledger table",
		"ledger toast options", "ledger index with options", "ledger child", "ledger rule",
		"ledger disabled rule", "ledger disable rule", "ledger covering index",
		"document table", "document row security", "document forced row security",
		"document read policy", "document write policy", "document restrictive policy",
		"ledger view", "booking table", "second partition", "default partition",
		"partitioned index", "nested partitioned table", "nested partition", "nested leaf",
		"schema usage grant", "extended statistics", "text search configuration",
	} {
		names[name] = true
	}

	f := pgfixture.Fixture{Name: "everything", Schema: "dbmeta_fixture"}
	for _, step := range pgfixture.Everything.Setup {
		if names[step.Name] {
			f.Setup = append(f.Setup, step)
		}
	}
	f.Teardown = []pgfixture.Step{
		{Name: "schema", Stmt: simple(`DROP SCHEMA IF EXISTS dbmeta_fixture CASCADE`)},
		{Name: "role", Stmt: simple(`DO $$BEGIN IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'dbmeta_fixture_role') THEN DROP OWNED BY dbmeta_fixture_role; DROP ROLE dbmeta_fixture_role; END IF; END$$`)},
	}
	return f
}

func simple(query string) dbmeta.Stmt { return dbmeta.Stmt{{{Query: query}}} }
