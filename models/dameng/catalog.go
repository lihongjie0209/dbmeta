package dameng

import (
	"database/sql"

	"github.com/xo/dbmeta"
)

func registerCatalog() {
	dbmeta.Types.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Type]{
		Stmt:   dbmeta.Always(`SELECT SYS_CONTEXT('USERENV','DB_NAME') AS "catalog",t.owner AS "schema",t.type_name AS "name",t.type_name AS "internal",LOWER(t.typecode) AS "kind",t.owner AS "owner" FROM ALL_TYPES t WHERE (@with_system=1 OR t.owner NOT IN (` + systemSchemas + `)) AND (@schema='' OR t.owner LIKE @schema) AND (@name='' OR t.type_name LIKE @name) ORDER BY t.owner,t.type_name`),
		Fields: fields("catalog", "schema", "name", "internal", "kind", "owner"), Params: params(false),
		Scan: func(r *sql.Rows) (dbmeta.Type, error) {
			var v dbmeta.Type
			err := r.Scan(&v.Catalog, &v.Schema, &v.Name, &v.Internal, &v.Kind, &v.Owner)
			return v, err
		},
	})
	dbmeta.MaterializedViews.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.MaterializedView]{
		Stmt:   dbmeta.Always(`SELECT SF_GET_SCHEMA_NAME_BY_ID(v.schid) AS "schema",v.mview_name AS "name",v.query AS "definition",'REFRESH '||v.refresh_method||' ON '||v.refresh_mode AS "options",c.comments AS "comment" FROM ALL_MVIEWS v LEFT JOIN ALL_TAB_COMMENTS c ON c.owner=SF_GET_SCHEMA_NAME_BY_ID(v.schid) AND c.table_name=v.mview_name WHERE (@with_system=1 OR SF_GET_SCHEMA_NAME_BY_ID(v.schid) NOT IN (` + systemSchemas + `)) AND (@schema='' OR SF_GET_SCHEMA_NAME_BY_ID(v.schid) LIKE @schema) AND (@name='' OR v.mview_name LIKE @name) ORDER BY 1,2`),
		Fields: fields("schema", "name", "definition", "options", "comment"), Params: params(false),
		Scan: func(r *sql.Rows) (dbmeta.MaterializedView, error) {
			var v dbmeta.MaterializedView
			err := r.Scan(&v.Schema, &v.Name, &v.Definition, &v.Options, &v.Comment)
			return v, err
		},
	})
	dbmeta.Roles.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Role]{
		Stmt:   dbmeta.Always(`SELECT p.name AS "name",CASE WHEN p.name IN ('SYSDBA','DBA') THEN 1 ELSE 0 END AS "superuser",CASE WHEN EXISTS(SELECT 1 FROM ALL_USERS u WHERE u.user_id=p.id) THEN 1 ELSE 0 END AS "can_login" FROM SYS.VSYSOBJECTS p WHERE p.type$ IN ('UR','ROLE') AND (@with_system=1 OR p.name NOT IN ('SYS','SYSDBA','SYSAUDITOR','SYSSSO','PUBLIC','DBA','RESOURCE','SOI','SVI','VTI')) AND (@name='' OR p.name LIKE @name) ORDER BY p.name`),
		Fields: fields("name", "superuser", "can_login"), Params: []dbmeta.Param{{Name: "name", Default: "", Desc: "principal name pattern"}, {Name: "with_system", Default: false, Desc: "include system principals"}},
		Scan: func(r *sql.Rows) (dbmeta.Role, error) {
			var v dbmeta.Role
			v.ConnLimit = -1
			err := r.Scan(&v.Name, &v.Superuser, &v.CanLogin)
			return v, err
		},
	})
	dbmeta.Databases.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Database]{
		Stmt:   dbmeta.Always(`SELECT d.name AS "name",'SYSDBA' AS "owner",CASE SF_GET_UNICODE_FLAG() WHEN 1 THEN 'UTF-8' WHEN 2 THEN 'EUC-KR' ELSE 'GB18030' END AS "encoding" FROM V$DATABASE d WHERE (@name='' OR d.name LIKE @name)`),
		Fields: fields("name", "owner", "encoding"), Params: []dbmeta.Param{{Name: "name", Default: "", Desc: "database name pattern"}},
		Scan: func(r *sql.Rows) (dbmeta.Database, error) {
			var v dbmeta.Database
			err := r.Scan(&v.Name, &v.Owner, &v.Encoding)
			return v, err
		},
	})
	dbmeta.Tablespaces.Register(dbmeta.Dameng, &dbmeta.Binding[dbmeta.Tablespace]{
		Stmt:   dbmeta.Always(`SELECT t.name AS "name" FROM V$TABLESPACE t WHERE (@name='' OR t.name LIKE @name) ORDER BY t.name`),
		Fields: fields("name"), Params: []dbmeta.Param{{Name: "name", Default: "", Desc: "tablespace name pattern"}},
		Scan: func(r *sql.Rows) (dbmeta.Tablespace, error) {
			var v dbmeta.Tablespace
			err := r.Scan(&v.Name)
			return v, err
		},
	})
}
