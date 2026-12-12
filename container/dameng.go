package container

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/xo/dbmeta"
)

// dameng is the image linked by the vendor download page on 2026-12-12.
// The official archive is imported locally and has no public registry.
// Its source is https://download.dameng.com/eco/dm8/dm8_20250506_x86_rh6_rq_single.tar.
// The requested DM8 baseline sets both ends of the version range.
var dameng = product{
	dialect: dbmeta.Dameng,
	name:    "dameng",
	image:   "dm8",
	port:    5236,
	startup: 3 * time.Minute,
	env:     map[string]string{"SYSDBA_PWD": Password, "SYSAUDITOR_PWD": Password, "SYSSSO_PWD": Password, "UNICODE_FLAG": "1", "CASE_SENSITIVE": "1", "BUFFER": "256"},
	init:    []string{"sh", "-c", `printf 'WHENEVER SQLERROR EXIT SQL.SQLCODE;\nCREATE USER IF NOT EXISTS DBMETA_USER IDENTIFIED BY "` + Password + `";\nGRANT CREATE SESSION TO DBMETA_USER;\nEXIT;\n' | LD_LIBRARY_PATH=/opt/dmdbms/bin /opt/dmdbms/bin/disql -S SYSDBA/'` + Password + `'@127.0.0.1:5236`},
	ready:   []string{"sh", "-c", "printf 'WHENEVER SQLERROR EXIT SQL.SQLCODE;\nSELECT 1;\nEXIT;\n' | LD_LIBRARY_PATH=/opt/dmdbms/bin /opt/dmdbms/bin/disql -S SYSDBA/'" + Password + "'@127.0.0.1:5236"},
	// disql takes the login on its command line and has no password environment.
	client: Client{Command: "/opt/dmdbms/bin/disql", build: func(c Connection) ([]string, []string) {
		return []string{"-S", c.User + "/" + c.Password + "@" + c.Host + ":" + strconv.Itoa(c.Port)}, nil
	}},
	url: func(port int) string {
		return fmt.Sprintf("dm://SYSDBA:%s@127.0.0.1:%d", url.QueryEscape(Password), port)
	},
	users: []Principal{{Role: User, User: "DBMETA_USER", dsn: func(port int) string { return fmt.Sprintf("dm://DBMETA_USER:%s@127.0.0.1:%d", Password, port) }, url: func(port int) string {
		return fmt.Sprintf("dm://DBMETA_USER:%s@127.0.0.1:%d", url.QueryEscape(Password), port)
	}}},
	dsn: func(port int) string {
		return fmt.Sprintf("dm://SYSDBA:%s@127.0.0.1:%d", Password, port)
	},
}

// Dameng is the locally imported official DM8 image for native integration tests.
var Dameng = list{}.add(dameng, Verified, "8").on("8", func(s *Server) {
	s.Tag = "dm8_20250506_rev270902_x86_rh6_64"
})
