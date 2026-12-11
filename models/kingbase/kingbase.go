// Package kingbase reads the KingbaseES catalog through its native Go driver.
//
// The model reads the pg_catalog compatibility views in KingbaseES V8 in
// PostgreSQL SQL mode. This does not select a PostgreSQL connection driver.
// The main version is server_version, which selects compatible catalog fields.
// The kingbase version key holds the vendor release from version().
// It answers 69 of the 80 questions. V8 has no catalog NOT NULL object,
// so that question needs a newer catalog and reports TooOld on V8.
// Table and schema lists also hide Kingbase's system schemas.
package kingbase

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/xo/dbmeta"
	"github.com/xo/dbmeta/dump"
	_ "github.com/xo/dbmeta/models/postgres"
)

// Release is the version key for the KingbaseES product release.
const Release = "kingbase"

var bannerVersion = regexp.MustCompile(`KingbaseES V([0-9]+)R([0-9]+)C([0-9]+)B([0-9]+)`)

func init() {
	pg, ok := dbmeta.PostgreSQL.Info()
	if !ok {
		panic("dbmeta: kingbase needs the postgres catalog model")
	}
	info := *pg
	info.VersionQuery = `SELECT version(), current_setting('server_version')`
	info.VersionColumns = 2
	info.ParseVersion = parseVersion
	// gokb exposes typed COPY rows, but no raw COPY data stream.
	info.Statements.CopyFromStdin = false
	dbmeta.RegisterDialect(dbmeta.Kingbase, &info)
	dump.RegisterLike(dbmeta.Kingbase, dbmeta.PostgreSQL, nil, nil)
	share(dbmeta.Schemas)
	share(dbmeta.Tables)
	share(dbmeta.Domains)
	share(dbmeta.Grants)
	share(dbmeta.AccessMethods)
	share(dbmeta.Aggregates)
	share(dbmeta.Casts)
	share(dbmeta.Collations)
	share(dbmeta.ColumnPrivileges)
	share(dbmeta.ColumnStats)
	share(dbmeta.Columns)
	share(dbmeta.Comments)
	share(dbmeta.ConstraintColumns)
	share(dbmeta.Constraints)
	share(dbmeta.Conversions)
	share(dbmeta.CurrentDatabase)
	share(dbmeta.CurrentSchema)
	share(dbmeta.CurrentUser)
	share(dbmeta.Databases)
	share(dbmeta.DefaultACLs)
	share(dbmeta.EnumValues)
	share(dbmeta.EventTriggers)
	share(dbmeta.ExtendedStats)
	share(dbmeta.ExtensionObjects)
	share(dbmeta.Extensions)
	share(dbmeta.ForeignDataWrappers)
	share(dbmeta.ForeignOptions)
	share(dbmeta.ForeignServers)
	share(dbmeta.ForeignTables)
	share(dbmeta.Functions)
	share(dbmeta.IndexColumns)
	share(dbmeta.Indexes)
	share(dbmeta.Inherits)
	share(dbmeta.Languages)
	share(dbmeta.LargeObjects)
	share(dbmeta.NotNulls)
	share(dbmeta.OperatorClasses)
	share(dbmeta.OperatorFamilies)
	share(dbmeta.OperatorFamilyFunctions)
	share(dbmeta.OperatorFamilyOperators)
	share(dbmeta.Operators)
	share(dbmeta.PartitionedTables)
	share(dbmeta.Partitions)
	share(dbmeta.Policies)
	share(dbmeta.Privileges)
	share(dbmeta.PublicationTables)
	share(dbmeta.Publications)
	share(dbmeta.RoleGrants)
	share(dbmeta.RoleSettings)
	share(dbmeta.Roles)
	share(dbmeta.RoutineParameters)
	share(dbmeta.Rules)
	share(dbmeta.Sequences)
	share(dbmeta.Settings)
	share(dbmeta.SubscriptionConnections)
	share(dbmeta.Subscriptions)
	share(dbmeta.Tablespaces)
	share(dbmeta.TextSearchConfigMaps)
	share(dbmeta.TextSearchConfigs)
	share(dbmeta.TextSearchDictionaries)
	share(dbmeta.TextSearchParserFunctions)
	share(dbmeta.TextSearchParserTokenTypes)
	share(dbmeta.TextSearchParsers)
	share(dbmeta.TextSearchTemplates)
	share(dbmeta.Triggers)
	share(dbmeta.Types)
	share(dbmeta.UserMappings)
	share(dbmeta.ViewDependencies)
	share(dbmeta.Views)
}

// catalogSQL keeps the common catalog statements and changes the vendor
// schema filter and the two name expressions measured on the native driver.
var catalogSQL = strings.NewReplacer(
	"<> 'information_schema'", "NOT IN ('information_schema', 'sys_catalog', 'sys', 'sysaudit', 'sysmac', 'sys_hm', 'src_restrict', 'anon', 'perf', 'xlog_record_read')",
	"SELECT c.collname FROM", "SELECT c.collname::text FROM",
	"ELSE pg_catalog.pg_get_userbyid(a.grantee) END", "ELSE pg_catalog.pg_get_userbyid(a.grantee)::text END",
)

func share[T any](q *dbmeta.Query[T]) {
	if !q.Adapt(dbmeta.PostgreSQL, dbmeta.Kingbase, catalogSQL.Replace) {
		panic("dbmeta: postgres registers no " + q.Name())
	}
}

func parseVersion(cols []string) (dbmeta.VersionSet, error) {
	if len(cols) < 2 {
		return dbmeta.VersionSet{}, dbmeta.ErrInvalidVersion
	}
	parts := bannerVersion.FindStringSubmatch(cols[0])
	if parts == nil {
		return dbmeta.VersionSet{}, dbmeta.ErrInvalidVersion
	}
	version := make([]string, 4)
	for i := range version {
		n, err := strconv.Atoi(parts[i+1])
		if err != nil {
			return dbmeta.VersionSet{}, dbmeta.ErrInvalidVersion
		}
		version[i] = strconv.Itoa(n)
	}
	own := dbmeta.ParseVersion(strings.Join(version, "."))
	own.Raw = parts[0]
	catalog := dbmeta.ParseVersion(cols[1])
	if catalog.Unknown {
		return dbmeta.VersionSet{}, dbmeta.ErrInvalidVersion
	}
	var set dbmeta.VersionSet
	set.Set("", catalog)
	set.Set(Release, own)
	set.Display = parts[0]
	return set, nil
}
