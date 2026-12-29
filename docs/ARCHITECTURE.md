# Architecture

## Overview

LastRun is a small Go CLI for tracking task execution. It stores state in a
single SQLite database file and exposes both a scripting-friendly command
surface and interactive TUI views. SQLite is provided by the pure-Go,
cgo-free `modernc.org/sqlite` driver, so the released binaries are statically
linked with no runtime dependencies and cross-compile for every target from a
single Linux runner.

## Project structure

```
last-run/
├── cmd/
│   └── lastrun/
│       └── main.go          # CLI entry point: wires cobra tree, runs via fang
├── main.go                  # Same entry point, for `go build .` at the repo root
├── internal/
│   ├── cli/                 # cobra commands, dispatch, ShouldRunTask()
│   ├── config/              # Per-user JSON config ($XDG_CONFIG_HOME/lastrun/config.json)
│   ├── db/                  # Connection, schema, typed CRUD helpers, task status
│   ├── model/               # Task struct + persistence
│   ├── format/              # Duration parse/format, RFC3339 helpers
│   ├── apperr/              # Sentinel errors + DurationParseError
│   ├── display/             # JSON status, log table, ANSI colour constants
│   ├── tui/                 # Bubble Tea interactive status view
│   ├── settings/            # Bubble Tea interactive settings editor
│   └── tuiutil/             # Shared TUI primitives (panels, overlays, controls)
├── examples/                # Example shell scripts
├── docs/                    # This file
├── Makefile                 # test / build / install / clean targets
└── go.mod / go.sum
```

## Core packages

### `cli`
The cobra command tree: `start`, `done`/`update`, `check`, `status`, `logs`,
`archive`, `set-retention`, `clear`, `delete`, `reset`, `settings`. (Shell
completion is provided automatically by cobra's built-in `completion` command,
covering bash/zsh/fish/powershell.) Commands are grouped for a tidy help layout,
which is rendered with styling by [`charmbracelet/fang`](https://github.com/charmbracelet/fang).
`cli` also owns `ShouldRunTask()`, the "is this task overdue?" check behind
`check`. The database handle is opened in a `PersistentPreRunE` hook and closed
when the command finishes. Handlers write to the command's output writer (so
tests can capture it), and `check` reports "due" by returning `ErrTaskDue`,
which prints nothing and `ExitCode` turns into exit status 1 (any other error
is 2).

### `config`
Loads and saves `$XDG_CONFIG_HOME/lastrun/config.json`, a small JSON file that
stores settings which must be resolved before the database is opened — currently
only `db_path`. A missing file is treated as an empty config, so first-run
behaviour is unchanged and no config file is created unless the user explicitly
changes the database location.

### `db`
Resolves the database path following the priority chain: `--db-path` flag /
`LASTRUN_DB_PATH` env → `$XDG_CONFIG_HOME/lastrun/config.json` (via the
`config` package) → `${XDG_DATA_HOME}/lastrun/data.db` (XDG default). Creates
the parent directory on demand and provides typed CRUD helpers over
`database/sql`. The connection pool is capped at a single connection to avoid
SQLite lock contention. Every query uses parameterized bindings. Also exposes
`CopyDatabase`, which uses SQLite's `VACUUM INTO` to snapshot the live database
to a new path without closing it.

`TaskStatus.Status()` and `TaskStatus.Elapsed()` are the single source of the
`running` / `due` / `ok` / `unknown` classification and elapsed time, shared by
the JSON output and the status TUI. `LogRetention()` returns the effective
retention period: the stored `log_retention`, `DefaultLogRetention` (30 days)
when unset, or 0 when it is `off`.

### `model`
`Task` is the in-memory representation of a row from the `tasks` table.
`Task.Update()` writes back to `tasks`, and when both `StartTime` and `LastRun`
are set it also appends an entry to `task_log` with the computed elapsed time
in milliseconds.

### `apperr`
Sentinel errors (`ErrMissingTaskID`, `ErrDataDirectoryNotFound`) and the
`DurationParseError` type, matchable via `errors.Is` / `errors.As`.

### `format`
Parses durations like `24h` / `7d` / `2w` / `3m` (months = 30 days), and formats
`time.Duration` values into compact human-readable strings. Timestamps are
persisted as RFC3339 UTC strings.

### `display`
Plain-output renderers driven from `cli` after the `db` layer returns data:

- `json.go` — `WriteTaskStatusJSON` serializes `lastrun status --json`:
  per-task ID, last-run time, elapsed time, and computed status.
- `table.go` — `WriteTaskLogs` renders `lastrun logs` as a bordered `lipgloss`
  table.
- `colors.go` — ANSI colour constants for the printf-style status messages.

### `tui` / `settings` / `tuiutil`
The interactive views, built on [Bubble Tea](https://github.com/charmbracelet/bubbletea)
and [Lip Gloss](https://github.com/charmbracelet/lipgloss):

- `tui` — The `lastrun status` view: sortable task table, per-task history
  drill-down with stats, delete-confirmation popups, and a `?` help overlay.
  It refreshes every 250 ms so elapsed counters tick live.
- `settings` — The `lastrun settings` editor: cursor-navigable list of settings
  (currently `db_location` and `log_retention`). Editing `db_location` triggers
  a choice overlay whose options adapt to whether the target path exists:
  **[M] Migrate** (VACUUM INTO), **[N] New empty DB**, or **[S] Switch** to an
  existing file. Press `e` to export the live database to any path, or `i` to
  import (switch to) an existing file. All location changes take effect on the
  next restart.
- `tuiutil` — Shared rendering primitives: titled rounded panels, the bottom
  controls bar, the help modal, and a centered overlay compositor.

## Storage

Three tables, all created idempotently in `db.InitDB()`:

```sql
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    last_run TEXT,        -- RFC3339 timestamp, NULL if not completed since the last start
    start_time TEXT,      -- RFC3339 timestamp of the last start, kept after done
    duration INTEGER      -- Most recently used `check --duration`, in seconds
);

CREATE TABLE task_log (
    id TEXT,
    end_time TEXT,
    elapsed_time INTEGER, -- Milliseconds between start and done
    PRIMARY KEY (id, end_time)
);

CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
```

The `settings` table is a generic key-value store; the only key currently in use
is `log_retention` (a duration string like `30d`, or `off` to disable cleanup).

Settings that must be known before the database is opened — currently only
`db_path` — are stored in a separate config file at
`$XDG_CONFIG_HOME/lastrun/config.json` rather than in the `settings` table.

Schema migrations are intentionally minimal: `InitDB()` runs the
`CREATE TABLE IF NOT EXISTS` statements, then attempts a best-effort
`ALTER TABLE tasks ADD COLUMN duration INTEGER`, ignoring the error if the
column already exists. There is no migration version table — the schema is small
and changes are additive. This is the same schema the original Rust version
used, so databases created by it work unchanged.

## Data flow

1. `cmd/lastrun/main.go` calls `cli.Execute`, which builds the cobra tree and
   runs it through `fang`. The repo-root `main.go` is an identical entry point
   so `go build .` at the repo root keeps working.
2. `PersistentPreRunE` calls `db.ResolveDBPath` (flag → config file → XDG
   default), then `db.Open` (which creates the parent directory if needed) and
   `InitDB()`.
3. The matched command calls into `model` (typed task ops) or `db` (bulk reads,
   archival, deletions).
4. After every `done`/`update`, `autoArchive()` deletes log entries older than
   `db.LogRetention()` (30 days by default); it does nothing when retention is
   `off`.
5. The result is handed to the appropriate renderer:
   - Plain printf for `start`/`done`/`check`/`archive`/`set-retention`/`clear`/
     `delete`/`reset`.
   - `display.WriteTaskLogs` for `logs`.
   - `display.WriteTaskStatusJSON` for `status --json`.
   - `tui.RunTUI` for `status` (default).
   - `settings.RunSettingsTUI` for `settings`.

## Versioning

The release version is injected at build time via
`-ldflags "-X main.version=<version>"` and exposed through `--version`. The CI
`build` job sets it from the next git tag (`RELEASE_VERSION`); local builds fall
back to `git describe --tags` (or `dev`). That means the binary always reports
the release version, even when built from a checkout where no tag is present.

## Dependencies

- **modernc.org/sqlite** — pure-Go SQLite, statically linked, no cgo
- **spf13/cobra** + **charmbracelet/fang** — CLI parsing and styled help
- **charmbracelet/bubbletea** + **lipgloss** — TUI rendering and input
- **adrg/xdg** — locating the platform data directory for the default DB path
