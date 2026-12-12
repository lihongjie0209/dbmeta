package dameng

import (
	"database/sql"

	"github.com/xo/dbmeta"
)

const systemSchemas = `'SYS', 'SYSAUDITOR', 'SYSSSO', 'CTISYS'`

func fields(names ...string) []dbmeta.Field {
	out := make([]dbmeta.Field, len(names))
	for i, n := range names {
		out[i].Name = n
	}
	return out
}
func params(child bool) []dbmeta.Param {
	out := []dbmeta.Param{{Name: "schema", Default: "", Desc: "schema name pattern"}, {Name: "name", Default: "", Desc: "object name pattern"}, {Name: "with_system", Default: false, Desc: "include system schemas"}}
	if child {
		out = append(out, dbmeta.Param{Name: "parent", Default: "", Desc: "table name pattern"})
	}
	return out
}

const schemaFilter = ` AND (@with_system = 1 OR s.object_name NOT IN (` + systemSchemas + `)) AND (@schema = '' OR s.object_name LIKE @schema) AND (@name = '' OR s.object_name LIKE @name)`
const relationFilter = ` AND (@with_system = 1 OR o.owner NOT IN (` + systemSchemas + `)) AND (@schema = '' OR o.owner LIKE @schema) AND (@name = '' OR o.object_name LIKE @name)`
const columnFilter = ` AND (@with_system = 1 OR c.owner NOT IN (` + systemSchemas + `)) AND (@schema = '' OR c.owner LIKE @schema) AND (@parent = '' OR c.table_name LIKE @parent) AND (@name = '' OR c.column_name LIKE @name)`

func registerRelations() {
	dbmeta.Schemas.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Schema]{
		Stmt:   dbmeta.Always(`SELECT SYS_CONTEXT('USERENV','DB_NAME') AS "catalog",s.object_name AS "name",s.owner AS "owner",NULL AS "comment" FROM ALL_OBJECTS s WHERE s.object_type='SCH'` + schemaFilter + ` ORDER BY s.object_name`),
		Fields: fields("catalog", "name", "owner", "comment"), Params: params(false),
		Scan: func(r *sql.Rows) (dbmeta.Schema, error) {
			var v dbmeta.Schema
			err := r.Scan(&v.Catalog, &v.Name, &v.Owner, &v.Comment)
			return v, err
		},
	})
	dbmeta.Tables.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Table]{
		Stmt:   dbmeta.Always(`SELECT SYS_CONTEXT('USERENV','DB_NAME') AS "catalog",o.owner AS "schema",o.object_name AS "name",LOWER(o.object_type) AS "type",c.comments AS "comment",s.owner AS "owner",CASE WHEN t.temporary='Y' THEN 'temporary' ELSE 'permanent' END AS "persistence",t.num_rows AS "rows" FROM ALL_OBJECTS o LEFT JOIN ALL_TAB_COMMENTS c ON c.owner=o.owner AND c.table_name=o.object_name LEFT JOIN ALL_TABLES t ON t.owner=o.owner AND t.table_name=o.object_name LEFT JOIN ALL_OBJECTS s ON s.object_type='SCH' AND s.object_name=o.owner WHERE o.object_type IN ('TABLE','VIEW')` + relationFilter + ` AND (@types = '' OR ` + dbmeta.InList(`@types`, `LOWER(o.object_type)`) + `) ORDER BY o.owner,o.object_name`),
		Fields: fields("catalog", "schema", "name", "type", "comment", "owner", "persistence", "rows"), Params: append(params(false), dbmeta.TypesParam()),
		Scan: func(r *sql.Rows) (dbmeta.Table, error) {
			var v dbmeta.Table
			err := r.Scan(&v.Catalog, &v.Schema, &v.Name, &v.Type, &v.Comment, &v.Owner, &v.Persistence, &v.Rows)
			return v, err
		},
	})
	// DM resolves identity functions even in a CASE branch that it does not choose.
	// Passing NULL as the argument keeps a view out of those table functions.
	dbmeta.Columns.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Column]{
		Stmt:   dbmeta.Always(`SELECT SYS_CONTEXT('USERENV','DB_NAME') AS "catalog",c.owner AS "schema",c.table_name AS "table",c.column_name AS "name",c.column_id AS "ordinal",CASE WHEN c.data_type IN ('VARCHAR','VARCHAR2','NVARCHAR2','CHAR','NCHAR','VARBINARY','BINARY') THEN c.data_type||'('||c.data_length||')' WHEN c.data_type IN ('DECIMAL','DEC','NUMBER','NUMERIC') AND c.data_precision IS NOT NULL THEN c.data_type||'('||c.data_precision||','||c.data_scale||')' ELSE c.data_type END AS "data_type",CASE c.nullable WHEN 'Y' THEN 1 ELSE 0 END AS "nullable",c.data_default AS "default",CASE WHEN EXISTS(SELECT 1 FROM ALL_CONS_COLUMNS cc JOIN ALL_CONSTRAINTS k ON k.owner=cc.owner AND k.constraint_name=cc.constraint_name WHERE cc.owner=c.owner AND cc.table_name=c.table_name AND cc.column_name=c.column_name AND k.constraint_type='P') THEN 1 ELSE 0 END AS "primary_key",CASE WHEN di.column_name IS NOT NULL THEN 'by default' ELSE '' END AS "identity",CAST(IDENT_SEED(CASE WHEN di.column_name IS NULL THEN NULL WHEN INSTR(c.owner,'"')=0 AND INSTR(c.table_name,'"')=0 THEN '"'||c.owner||'"."'||c.table_name||'"' WHEN INSTR(c.owner,'.')=0 AND INSTR(c.table_name,'.')=0 THEN c.owner||'.'||c.table_name ELSE NULL END) AS VARCHAR(80)) AS "identity_start",CAST(IDENT_INCR(CASE WHEN di.column_name IS NULL THEN NULL WHEN INSTR(c.owner,'"')=0 AND INSTR(c.table_name,'"')=0 THEN '"'||c.owner||'"."'||c.table_name||'"' WHEN INSTR(c.owner,'.')=0 AND INSTR(c.table_name,'.')=0 THEN c.owner||'.'||c.table_name ELSE NULL END) AS VARCHAR(80)) AS "identity_increment",NULLIF(c.virtual_column,'NO') AS "generated",m.comments AS "comment" FROM ALL_TAB_COLS c LEFT JOIN (SELECT so.name AS schema_name,o.name AS table_name,sc.name AS column_name FROM SYS.VSYSOBJECTS o JOIN SYS.VSYSOBJECTS so ON so.id=o.schid JOIN SYS.VSYSCOLUMNS sc ON sc.id=o.id WHERE BITAND(sc.info2,1)=1 AND o.type$='SCHOBJ' AND o.subtype$ IN ('UTAB','STAB')) di ON di.schema_name=c.owner AND di.table_name=c.table_name AND di.column_name=c.column_name LEFT JOIN ALL_COL_COMMENTS m ON m.owner=c.owner AND m.table_name=c.table_name AND m.column_name=c.column_name WHERE c.hidden_column='NO'` + columnFilter + ` ORDER BY c.owner,c.table_name,c.column_id`),
		Fields: fields("catalog", "schema", "table", "name", "ordinal", "data_type", "nullable", "default", "primary_key", "identity", "identity_start", "identity_increment", "generated", "comment"), Params: params(true),
		Scan: func(r *sql.Rows) (dbmeta.Column, error) {
			var v dbmeta.Column
			err := r.Scan(&v.Catalog, &v.Schema, &v.Table, &v.Name, &v.Ordinal, &v.DataType, &v.Nullable, &v.Default, &v.PrimaryKey, &v.Identity, &v.IdentityStart, &v.IdentityIncrement, &v.Generated, &v.Comment)
			return v, err
		},
	})
}
