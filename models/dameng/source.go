package dameng

import (
	"database/sql"
	"regexp"

	"github.com/xo/dbmeta"
)

// DM stores one complete statement rather than one row for each source line.
var createPrefix = regexp.MustCompile(`(?i)^\s*CREATE\s+(?:OR\s+REPLACE\s+)?`)

func sourceBody(text string) string { return createPrefix.ReplaceAllString(text, "") }

func registerSource() {
	dbmeta.Source.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.SourceLine]{
		Stmt:   dbmeta.Always(`SELECT s.owner AS "schema",s.name AS "name",CASE s.type WHEN 'TRIG' THEN 'trigger' ELSE LOWER(s.type) END AS "type",1 AS "line",s.text AS "text" FROM ALL_SOURCE s WHERE s.type IN ('FUNCTION','PROCEDURE','PACKAGE','PACKAGE BODY','TYPE','TYPE BODY','TRIG','TRIGGER') AND s.text IS NOT NULL AND (@with_system=1 OR s.owner NOT IN (` + systemSchemas + `)) AND (@schema='' OR s.owner LIKE @schema) AND (@name='' OR s.name LIKE @name) ORDER BY s.owner,s.name,s.type`),
		Fields: []dbmeta.Field{{Name: "schema"}, {Name: "name"}, {Name: "type"}, {Name: "line", Desc: "one complete source statement is the first logical line"}, {Name: "text", Desc: "the complete source after the leading CREATE OR REPLACE"}},
		Params: params(false),
		Scan: func(rows *sql.Rows) (dbmeta.SourceLine, error) {
			var v dbmeta.SourceLine
			err := rows.Scan(&v.Schema, &v.Name, &v.Type, &v.Line, &v.Text)
			v.Text = sourceBody(v.Text)
			return v, err
		},
	})
	dbmeta.Functions.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Function]{
		Stmt:   dbmeta.Always(`SELECT SYS_CONTEXT('USERENV','DB_NAME') AS "catalog",p.owner AS "schema",p.object_name AS "name",TO_CHAR(p.object_id) AS "id",LOWER(p.object_type) AS "kind",(SELECT a.data_type FROM ALL_ARGUMENTS a WHERE a.owner=p.owner AND a.object_id=p.object_id AND a.data_level=0 AND a.position=0) AS "result_type",(SELECT LISTAGG(a.data_type,', ') WITHIN GROUP(ORDER BY a.position) FROM ALL_ARGUMENTS a WHERE a.owner=p.owner AND a.object_id=p.object_id AND a.data_level=0 AND a.position>0) AS "arg_types",CASE p.deterministic WHEN 'YES' THEN 'immutable' ELSE 'volatile' END AS "volatility",CASE p.parallel WHEN 'YES' THEN 'safe' ELSE 'unsafe' END AS "parallel",p.owner AS "owner",CASE p.authid WHEN 'CURRENT_USER' THEN 'invoker' ELSE 'definer' END AS "security",CASE p.interface WHEN 'YES' THEN 'EXTERNAL' ELSE 'PL/SQL' END AS "language",(SELECT s.text FROM ALL_SOURCE s WHERE s.owner=p.owner AND s.name=p.object_name AND s.type=p.object_type AND ROWNUM=1) AS "definition" FROM ALL_PROCEDURES p WHERE p.procedure_name IS NULL AND p.object_type IN ('FUNCTION','PROCEDURE') AND p.aggregate='NO' AND (@with_system=1 OR p.owner NOT IN (` + systemSchemas + `)) AND (@schema='' OR p.owner LIKE @schema) AND (@name='' OR p.object_name LIKE @name) ORDER BY p.owner,p.object_name`),
		Fields: fields("catalog", "schema", "name", "id", "kind", "result_type", "arg_types", "volatility", "parallel", "owner", "security", "language", "definition"),
		Params: params(false),
		Scan: func(rows *sql.Rows) (dbmeta.Function, error) {
			var v dbmeta.Function
			err := rows.Scan(&v.Catalog, &v.Schema, &v.Name, &v.ID, &v.Kind, &v.ResultType, &v.ArgTypes, &v.Volatility, &v.Parallel, &v.Owner, &v.Security, &v.Language, &v.Definition)
			return v, err
		},
	})
}
