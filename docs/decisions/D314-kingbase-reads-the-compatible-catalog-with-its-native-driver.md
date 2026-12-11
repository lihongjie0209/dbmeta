# D314. Kingbase reads the compatible catalog with its native driver

Status: Proposed.

Tested on the supplied V8 image on 2026-12-11.

Kingbase connections use the official gokb source. The server in the supplied
V8 image reports KingbaseES V008R006C009B0014 and a catalog version of 12.1.
The image runs in PostgreSQL SQL mode with case sensitive names.

The model uses the pg_catalog compatibility views that this server provides.
It selects query fragments with server_version and stores the vendor release
under the kingbase version key. It keeps a dialect of its own.

Query.Adapt copies the statement fragments of a binding and rewrites their SQL.
It keeps the scanner, fields and version gates. The source binding stays
unchanged. Kingbase uses it to exclude its system schemas from ordinary
lists and to cast two name expressions to text. On the native driver an
empty name value arrives as NULL, while an empty text value stays empty.
The domain collation and the PUBLIC grant name need this cast.

The model copies the PostgreSQL dump style and type rules for this SQL mode.
The tests measure the shared statements, typed values and privilege parity.
No V9 or Oracle SQL mode support is claimed by the V8 run. Raw COPY data has
no public driver API. The client uses gokb's typed COPY API instead.

The snapshot follows the PostgreSQL catalog paths for domains, composite
types, partitions and grants. It omits event triggers whose functions belong
to sysaudit. Kingbase creates those audit triggers in each new database, so
restoring them fails with a duplicate trigger. The native dump and restore
tests cover this path, a separate schema and data restore, and SQLite copies.
