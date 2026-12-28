# Storage: how it is built

The tables, their columns and the data flow are in
[docs/ARCHITECTURE.md](../../../docs/ARCHITECTURE.md). All SQL is in
`internal/db/db.go`, except the four task statements in
`internal/model/model.go`.

## The driver

`modernc.org/sqlite` is SQLite in pure Go, without cgo. Binaries are static and
every release target cross-compiles from one Linux machine, so a dependency
that needs cgo would break the [releases](../releases/design.md). The file
format is standard SQLite.

`Open` caps the pool at one connection, which keeps the process from locking
itself out, and sets `busy_timeout = 5000` and WAL journal mode for other
processes. In WAL mode there are `-wal` and `-shm` files beside the database
while it is open, so copy a live one with the export in `lastrun settings`
(`CopyDatabase`, SQLite's `VACUUM INTO`), not with `cp`.

## Location

`ResolveDBPath` follows the order in the spec. `LASTRUN_DB_PATH` is only the
default value of the `--db-path` flag, which is why the flag wins.

`db_path` can't live in the `settings` table, because it has to be known before
the database is opened. It is in `config.json` (`internal/config/config.go`)
under `$XDG_CONFIG_HOME/lastrun/`. Without that variable the `xdg` library
picks the platform's directory, which on macOS is
`~/Library/Application Support`, not `~/.config`.

`configPath` reads `XDG_CONFIG_HOME` itself because the `xdg` library caches
its paths when the package loads, and tests set the variable later. The data
directory does come from that cache, so setting `XDG_DATA_HOME` inside a test
changes nothing: pass a path.

Nothing expands or resolves a path. A relative `db_path` means a different
database in each working directory, and `~` is taken as a directory name.

## Schema changes

`InitDB` runs on every command: `CREATE TABLE IF NOT EXISTS` for the three
tables, then an `ALTER TABLE … ADD COLUMN duration` whose error is ignored,
because it fails on every database that has the column. There is no version
table. Follow the same pattern for a new column: add it to the `CREATE TABLE`,
add a best-effort `ALTER TABLE`, and let it be null.

`CleanDB` (the `reset` command) drops `tasks` and creates it from the same
`createTasksTable` constant.

## Timestamps

`FormatRFC3339` writes UTC with a `+00:00` offset and trailing zeros trimmed
from the fraction, matching what the original Rust version wrote. `task_log` is
ordered, and cut off at the retention period, by comparing these strings, so
write timestamps through that function only. `end_time` is part of the log's
primary key: the history view deletes an entry by its raw string
(`LogEntry.Raw`), never by a time formatted again.

## Retention

`log_retention` in the `settings` table holds a duration, or `off`. `off`, in
any case, and `0` are stored as `off` by `SetLogRetention`; `LogRetention`
turns that into 0, and a missing or unreadable value into
`DefaultLogRetention`. Write the setting through `SetLogRetention`, which
validates it: an unreadable value would silently mean 30 days. `autoArchive` in
`internal/cli/cli.go` does the deleting after `done`.

A retention must never come out negative: the cutoff would be in the future, and
every `done` would delete the whole log. `ParseDuration` refuses a negative
number, and one so large that it overflows into one. A negative value that an
older version stored is unreadable now, so it means 30 days.
