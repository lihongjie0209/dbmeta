// Package fixture builds the native DM8 objects used by the metadata tests.
// The core tables follow the Oracle fixture and use a separate DM schema.
package fixture

import (
	"github.com/xo/dbmeta"
	ofixture "github.com/xo/dbmeta/models/oracle/fixture"
)

// Everything is the schema that the native DM8 catalog tests read.
var Everything = build()

func build() ofixture.Fixture {
	names := map[string]bool{"author": true, "book": true, "region": true, "shipment": true, "recent": true, "index": true, "sequence": true, "table comment": true, "column comment": true, "function": true, "procedure": true, "trigger": true, "author rows": true, "book rows": true}
	f := ofixture.Fixture{Name: "everything", Schema: "DBMETA_FIXTURE", Setup: []ofixture.Step{{Name: "schema", Stmt: dbmeta.Always(`CREATE SCHEMA DBMETA_FIXTURE`)}}}
	for _, step := range ofixture.Everything.Setup {
		if names[step.Name] {
			f.Setup = append(f.Setup, step)
		}
	}
	f.Setup = append(f.Setup, ofixture.Step{Name: "identity table", Stmt: dbmeta.Always(`CREATE TABLE dbmeta_fixture.identity_values (id INTEGER IDENTITY(10,5) PRIMARY KEY, label VARCHAR(40), precise FLOAT)`)})
	f.Setup = append(f.Setup, ofixture.Step{Name: "identity row", Stmt: dbmeta.Always(`INSERT INTO dbmeta_fixture.identity_values(label,precise) VALUES('first',1.23456789012345)`)})
	f.Setup = append(f.Setup, ofixture.Step{Name: "quoted table", Stmt: dbmeta.Always(`CREATE TABLE dbmeta_fixture."Mixed Case.Table" ("Identity Id" INTEGER IDENTITY(20,7),"quoted text" VARCHAR(40))`)})
	f.Setup = append(f.Setup, ofixture.Step{Name: "embedded quote identity", Stmt: dbmeta.Always(`CREATE TABLE dbmeta_fixture."Quote""Name" ("id" INTEGER IDENTITY(30,2))`)}, ofixture.Step{Name: "unrepresentable identity name", Stmt: dbmeta.Always(`CREATE TABLE dbmeta_fixture."Dot.Quote""Name" ("id" INTEGER IDENTITY(40,3))`)})
	f.Teardown = []ofixture.Step{{Name: "schema", Stmt: dbmeta.Always(`DROP SCHEMA IF EXISTS DBMETA_FIXTURE CASCADE`)}}
	return f
}
