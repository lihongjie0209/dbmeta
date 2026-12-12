// Package dameng reads the DM8 catalog through the native Go driver.
// It answers 34 of the 80 questions on the official DM8 image.
package dameng

import (
	"regexp"
	"strings"

	"github.com/xo/dbmeta"
	"github.com/xo/dbmeta/dump"
	_ "github.com/xo/dbmeta/models/oracle"
)

func init() {
	base, ok := dbmeta.Oracle.Info()
	if !ok {
		panic("dbmeta: dameng needs the oracle model")
	}
	info := *base
	info.Placeholder = func(int) string { return "?" }
	info.VersionQuery = `SELECT BANNER, ID_CODE() FROM V$VERSION WHERE ROWNUM = 1`
	info.VersionColumns = 2
	info.ParseVersion = parseVersion
	info.Fold = dbmeta.FoldUpper
	info.ColumnAlign = dbmeta.RightAligned("TINYINT", "SMALLINT", "INT", "INTEGER", "BIGINT", "DECIMAL", "NUMERIC", "NUMBER", "REAL", "FLOAT", "DOUBLE")
	info.IsBinary = dbmeta.BinaryNames("BINARY", "VARBINARY", "BLOB", "IMAGE", "RAW", "LONG RAW")
	info.IsGUID = nil
	info.SuperuserQuery = `SELECT CASE WHEN USER = 'SYSDBA' THEN 1 ELSE 0 END`
	info.DescribeResult = nil
	info.TypeNames = nil
	info.TimeKind = dbmeta.TimeKinds(map[dbmeta.TimeKind][]string{
		dbmeta.TimeDate:      {"DATE"},
		dbmeta.TimeStamp:     {"TIMESTAMP", "DATETIME"},
		dbmeta.TimeStampZone: {"TIMESTAMP WITH TIME ZONE"},
	})
	dbmeta.RegisterDialect(dbmeta.Dameng, &info)
	registerRelations()
	registerCatalog()
	registerSource()
	share(dbmeta.ColumnStats)
	share(dbmeta.Grants)
	share(dbmeta.Aggregates)
	share(dbmeta.RoutineParameters)
	share(dbmeta.Privileges)
	share(dbmeta.ForeignServers)
	share(dbmeta.Constraints)
	share(dbmeta.ConstraintColumns)
	share(dbmeta.Indexes)
	share(dbmeta.IndexColumns)
	share(dbmeta.Sequences)
	share(dbmeta.Views)
	share(dbmeta.CurrentDatabase)
	share(dbmeta.CurrentSchema)
	share(dbmeta.CurrentUser)
	share(dbmeta.Synonyms)
	share(dbmeta.ViewDependencies)
	share(dbmeta.Subpartitions)
	share(dbmeta.Comments)
	share(dbmeta.Triggers)
	share(dbmeta.EventTriggers)
	share(dbmeta.PartitionedTables)
	share(dbmeta.Partitions)
	share(dbmeta.Policies)

	dump.RegisterLike(dbmeta.Dameng, dbmeta.Oracle, func(t *dump.Types) { t.Parse = parseType; t.Render = renderType }, func(s *dump.Style) {
		s.Column = column
		s.ConstraintName = constraintName
		s.RefuseColumn = func(c dump.Column) string {
			if c.Identity != "" && (c.IdentityStart == "" || c.IdentityIncrement == "") {
				return "the native identity function cannot read the seed or increment of this name"
			}
			return ""
		}
		s.Quote = func(name string) string { return dbmeta.QuoteIdentifier(name, `"`, `"`) }
		s.QuoteIdentifierFor = nil
		s.IdentityAfter = nil
		s.IdentityInsert = func(table string, on bool) string {
			state := "OFF"
			if on {
				state = "ON"
			}
			return "SET IDENTITY_INSERT " + table + " " + state
		}
		s.UseSchema = func(q string) string { return "SET SCHEMA " + q }
		s.ObjectTables = false
		s.TableOptions = nil
		s.SelectColumn = nil
		s.ExpressionColumn = nil
		s.ReferenceGrant = nil
		s.Principal = nil
		s.CreateSchema = func(q string) string { return "CREATE SCHEMA " + q }
		s.SchemaSetup = nil
		s.ExistingSchemas = []string{"SYS", "SYSDBA", "SYSAUDITOR", "SYSSSO"}
		s.Preamble = nil
		s.Session = nil
	})
}

func parseVersion(cols []string) (dbmeta.VersionSet, error) {
	if len(cols) < 2 || !strings.HasPrefix(cols[0], "DM Database Server") {
		return dbmeta.VersionSet{}, dbmeta.ErrInvalidVersion
	}
	var set dbmeta.VersionSet
	set.Set("", dbmeta.V(8))
	set.Display = strings.TrimSpace(cols[0]) + " " + strings.TrimSpace(cols[1])
	return set, nil
}

func share[T any](q *dbmeta.Query[T]) {
	if !q.Adapt(dbmeta.Oracle, dbmeta.Dameng, rewriteSQL) {
		panic("dbmeta: oracle registers no " + q.Name())
	}
}

var catalogSQL = strings.NewReplacer("'SYS', 'SYSTEM', 'SYSAUX'", "'SYS', 'SYSDBA', 'SYSAUDITOR', 'SYSSSO', 'CTISYS', 'SYSTEM', 'SYSAUX'")

var oracleSystemFilter = regexp.MustCompile(`NOT IN \('SYS', 'SYSTEM', 'SYSAUX',[^)]*\)`)

var emptyFilter = regexp.MustCompile(`(@[a-z_]+) IS NULL`)

func rewriteSQL(s string) string {
	if strings.Contains(s, "AND (@name IS NULL OR i.index_name LIKE @name)") {
		s += ` AND EXISTS(SELECT 1 FROM all_ind_columns dc WHERE dc.index_owner=i.owner AND dc.index_name=i.index_name)`
	}
	s = oracleSystemFilter.ReplaceAllString(s, "NOT IN ("+systemSchemas+")")
	s = catalogSQL.Replace(s)
	s = emptyFilter.ReplaceAllString(s, "($1 IS NULL OR $1 = '')")
	return strings.NewReplacer("p.table_schema", "p.owner", "FROM all_col_privs p", "FROM (SELECT grantor,grantee,table_schema AS owner,table_name,column_name,privilege,grantable FROM all_col_privs) p", "all_tab_col_statistics", "all_tab_columns", "p.interval", "p.\"INTERVAL\"", "t.interval", "t.\"INTERVAL\"", "p.function", "p.\"FUNCTION\"").Replace(s)
}
