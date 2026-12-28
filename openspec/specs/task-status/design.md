# Task status: how it is built

- `internal/model/model.go`: `Task` (ID, last run, start time), and `Select`,
  `Ensure`, `Insert` and `Update`.
- `internal/db/db.go`: `TaskStatus`, the same row with its stored threshold,
  and its `Status` and `Elapsed` methods.
- `internal/display/json.go`: `WriteTaskStatusJSON`.

`TaskStatus.Status` and `TaskStatus.Elapsed` are the only place the rules live.
The status view and the JSON snapshot used to carry a copy each. Both methods
take `now` as an argument, so one rendering uses one moment throughout and the
tests need no clock.

`Task.Update` writes the row and, when both times are set, inserts the
`task_log` entry. So the log follows from the state of the task, not from which
command ran: `start` and `clear` add nothing because they null the last run,
and `start_time` stays set after `done`, so a second `done` logs again. A test
in `internal/cli/cli_test.go` pins that. `Task` doesn't know the threshold:
`UpdateTaskDuration` writes it separately, and `Update` leaves it alone, so it
survives `start` and `clear`.

`ParseRFC3339Opt` turns an unreadable timestamp in `tasks` into "not set"
without an error, while `GetTaskLogs` fails on one in `task_log`.

`WriteTaskStatusJSON` marks the optional fields as pointers without
`omitempty`, which is what makes them `null` rather than absent. Scripts read
this output: adding a key is safe, renaming or dropping one is not.
