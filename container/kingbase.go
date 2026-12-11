package container

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/xo/dbmeta"
)

// KingbaseUser is the ordinary login for reading the public test schema.
const KingbaseUser = "dbmeta_user"

// kingbase is the supplied V8 image for native gokb integration tests.
// V9 is not measured yet. The digest pins the downstream image. It starts in
// PostgreSQL SQL mode with case sensitive names and uses the native driver.
var kingbase = product{
	dialect: dbmeta.Kingbase,
	name:    "kingbase",
	image:   "docker.io/lihongjie0209/kingbase",
	port:    54321,
	env:     map[string]string{"DB_USER": "system", "DB_PASSWORD": Password, "DB_MODE": "pg", "ENABLE_CI": "no"},
	ready:   []string{"sh", "-c", "KINGBASE_PASSWORD='" + Password + "' ksql -h 127.0.0.1 -p 54321 -U system -d test -v ON_ERROR_STOP=1 -c 'SELECT 1'"},
	client: Client{Command: "ksql", build: func(c Connection) ([]string, []string) {
		return []string{"-h", c.Host, "-p", strconv.Itoa(c.Port), "-U", c.User, "-d", c.Database}, withEnv("KINGBASE_PASSWORD", c.Password)
	}},
	init: []string{"env", "KINGBASE_PASSWORD=" + Password, "ksql", "-h", "127.0.0.1", "-p", "54321", "-U", "system", "-d", "test", "-v", "ON_ERROR_STOP=1", "-c",
		`DO $$BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '` + KingbaseUser + `') THEN CREATE ROLE ` + KingbaseUser + ` LOGIN PASSWORD '` + Password + `'; END IF; END$$;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT CONNECT ON DATABASE test TO ` + KingbaseUser + `;
GRANT USAGE ON SCHEMA public TO ` + KingbaseUser + `;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO ` + KingbaseUser + `;
ALTER DEFAULT PRIVILEGES FOR ROLE system IN SCHEMA public GRANT SELECT ON TABLES TO ` + KingbaseUser + `;`},
	dsn:   kingbaseURL("system"),
	users: []Principal{{Role: User, User: KingbaseUser, dsn: kingbaseURL(KingbaseUser)}},
}

func kingbaseURL(user string) func(int) string {
	return func(port int) string {
		return fmt.Sprintf("kingbase://%s:%s@127.0.0.1:%d/test?sslmode=disable", user, url.QueryEscape(Password), port)
	}
}

// Kingbase is the V8 image verified with the native gokb driver.
var Kingbase = list{}.add(kingbase, Verified, "8").on("8", func(s *Server) {
	s.Tag = "v8@sha256:9f713f8ec943be81bd4dbb321e2158b0ba24e67cd95f2c2864225c37c2ce8d9e"
})
