# LastRun

A Go CLI (`lastrun`) that records when tasks last ran: start and done times,
history, whether a task is due, and an interactive status view. State is one
SQLite file. This is a **public, open-source** project; binaries are on the
[releases page](https://github.com/eveenendaal/last-run/releases).

## Commands

```bash
make test                       # go test ./...
make build                      # dist/lastrun and dist/lastrun.sha256
GOOS=windows GOARCH=amd64 make build   # cross-compile for another target
make install                    # build into $GOBIN (or $GOPATH/bin)
make clean                      # remove dist/
go test ./internal/cli -run TestCheck   # one test
go run ./cmd/lastrun --db-path /tmp/lastrun-dev.db status   # run from source
```

Without `--db-path` or `LASTRUN_DB_PATH`, a run from source uses your real
database.

## Layout

- `cmd/lastrun/main.go`, `main.go`: the same entry point twice.
- `internal/cli/`: the command tree and handlers.
- `internal/db/`, `internal/model/`: schema, queries, status rules.
- `internal/config/`: the config file that holds the database location.
- `internal/tui/`, `internal/settings/`, `internal/tuiutil/`: the interactive
  views.
- `internal/format/`, `internal/display/`, `internal/apperr/`: durations and
  times, plain output, errors.
- `docs/ARCHITECTURE.md`: packages, tables and data flow. `README.md`: what
  every command and key does.

## Specs

Read a part's `spec.md` (what it does) and `design.md` (how it is built and
why) before changing it, and update them in the same commit. New detail goes
there, not here.

| Spec | Read it before |
| --- | --- |
| [commands](openspec/specs/commands/) | adding or changing a command, flag, exit status, message or duration format |
| [task-status](openspec/specs/task-status/) | changing what `start` and `done` record, the status rules or `status --json` |
| [storage](openspec/specs/storage/) | touching the schema, a query, timestamps, the database location or log retention |
| [interactive-views](openspec/specs/interactive-views/) | changing the status view, the settings editor or their keys |
| [releases](openspec/specs/releases/) | changing a workflow, the `Makefile`, a build target or the version |

## Rules

- `check` reports a due task by returning `ErrTaskDue`, never with `os.Exit`.
  Its exit status and the keys of `status --json` are what scripts depend on.
- Handlers print through `appContext.printf`, so `--quiet` works and tests can
  capture the output.
- The status rules live in `TaskStatus.Status` and `TaskStatus.Elapsed` only.
- No cgo. Every release target is cross-compiled on one Linux runner.
- Schema changes are additive: existing `data.db` files must keep working.
- Tests never touch the user's own files: use a temporary database and set
  `XDG_CONFIG_HOME` to an empty directory (`newDBPath` in
  `internal/cli/cli_test.go`).
- A push to `master` that changes Go code, the modules, the `Makefile` or a
  workflow publishes a release. Never bump a version by hand.

## Before committing

`gofmt -l .` prints nothing, `go vet ./...` is clean and `make test` passes.
Pull requests need the `test` check.
