# Commands: how it is built

What each command does for a user is in the [README](../../../README.md); how
the packages fit together is in
[docs/ARCHITECTURE.md](../../../docs/ARCHITECTURE.md). This is the rest.

## Files

- `internal/cli/cli.go`: the whole command tree, one `new…Cmd` constructor per
  command, and `ShouldRunTask`.
- `internal/format/format.go`: `ParseDuration`, `FormatDuration` and the
  timestamp helpers.
- `internal/apperr/apperr.go`: `ErrMissingTaskID`,
  `ErrDataDirectoryNotFound`, `DurationParseError`.
- `internal/display/`: ANSI colours, the `logs` table, the JSON snapshot.
- `cmd/lastrun/main.go` and the root `main.go`: the same entry point twice, so
  `go build .` at the root works too. Both only call `cli.Execute` and exit
  with `cli.ExitCode` of what it returns. Change them together.

## Exit statuses

`check` returns the sentinel `ErrTaskDue` when a task is due. `Execute` gives
`fang` an error handler that prints every error but that one, and `ExitCode`
turns it into 1 and any other error into 2, so a due task exits 1 in silence.
Never call `os.Exit` in a handler: the tests drive the real command tree
in-process, and the database is closed by a `defer` in `Execute` (cobra skips
`PersistentPostRun` when a command fails).

Failures of every command exit 2, not only `check`'s: a mistyped subcommand
fails before `check` is reached and must not read as due. `check … ||
run-the-thing` still runs the thing on 2; a script that shouldn't has to test
for 1.

## Output

Handlers print through `appContext.printf`, which writes to the command's own
output and honours `--quiet`. The one exception is the question in `archive`,
which is written whatever `--quiet` says; the summary above it is not.

`appContext` also carries the open database and its path. `PersistentPreRunE`
on the root command fills it, so every subcommand opens the database before its
handler runs, cobra's own `completion` included. `--help`, `--version` and a
bare `lastrun` don't.

`status --json` and `status` share only their `--id` filter. The snapshot is
ordered by ID, and `--sort` is neither used nor checked with `--json`.

## Durations

`ParseDuration` takes one number and one suffix, and `m` is months (30 days),
not minutes. It refuses a negative number, and one too large to hold (over some
292 years), because either would turn a log cutoff into a moment in the future.

`ShouldRunTask` calls a task due at exactly the threshold (`>=`), while
`TaskStatus.Status` calls it due only past it (`>`).

`archive` without `--older-than` takes the stored retention, or
`DefaultLogRetention` when cleanup is off, and prints that period in whole
days: a retention of `12h` is applied as 12 hours but reads as `0d`.

## Adding a command

Write a `new…Cmd(app)` constructor, give it one of the four `GroupID`s
(`workflow`, `logs`, `tasks`, `config`), add it in `newRootCmd`, and register
`--id` with `idFlag` so `-i` works too. Describe it in the README.

`fang` styles the help and the errors, and it must match the version of
`charmbracelet/x/ansi`: an update of one without the other has broken the
build before.

## Tests

`internal/cli/cli_test.go` runs the real tree with `runCLI`, against a
temporary database from `newDBPath`, which also points `XDG_CONFIG_HOME` at an
empty directory. Use both, or a test reads the developer's own config file.
