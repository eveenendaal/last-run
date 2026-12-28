# Task Status Specification

## Purpose

What starting and finishing a task records, and how its status, its elapsed time and the JSON snapshot follow from that.

## Requirements

### Requirement: Four statuses

A task's status SHALL be `running` when it was started and has not finished since, `unknown` when it has neither a start nor a finish, `due` when it finished longer ago than the threshold of its last `check`, and `ok` otherwise. A finished task without a stored threshold MUST be `ok` however old it is.

#### Scenario: Started, not finished

- **WHEN** a task has been started and not marked done
- **THEN** its status is `running`

#### Scenario: Never checked

- **WHEN** a task finished a year ago and was never checked
- **THEN** its status is `ok`

### Requirement: Starting clears the last run

`start` SHALL record the start time and clear the task's last run. There is no way to record a failure: a run that never finishes MUST stay `running`, and due for `check`.

#### Scenario: The job crashes

- **WHEN** a task is started and its job dies before `done`
- **THEN** the task stays `running`
- **AND** `check` reports it as due

### Requirement: Finishing records a run

`done` SHALL set the last run and keep the start time. When there is a start time it SHALL also add a log entry with the time between the two.

#### Scenario: Done without a start

- **WHEN** `done` runs for a task that was never started
- **THEN** the last run is recorded
- **AND** no log entry is added

#### Scenario: Done twice

- **WHEN** `done` runs twice after one `start`
- **THEN** there are two log entries, both measured from that start

### Requirement: Elapsed time

The elapsed time SHALL be the time since the start for a running task, and start to finish for a finished one. A finished task without an earlier start MUST have none.

#### Scenario: Running task

- **WHEN** a task was started 90 seconds ago
- **THEN** its elapsed time is 90 seconds and counting

### Requirement: One status everywhere

The interactive view and the JSON snapshot SHALL report the same status and elapsed time for a task.

#### Scenario: A due task

- **WHEN** the interactive view shows a task as due
- **THEN** `status --json` gives it the status `due`

### Requirement: JSON snapshot

`status --json` SHALL print an object with a `tasks` array and a `timestamp`. Every task MUST carry every key, with `null` for a value it lacks, and no tasks MUST be an empty array. Elapsed time and time since the last run are in milliseconds, the threshold (`duration`) in seconds, each with a formatted twin.

#### Scenario: A task that was never finished

- **WHEN** a task has no last run
- **THEN** its `last_run` key is present and `null`

#### Scenario: No tasks

- **WHEN** nothing is tracked
- **THEN** `tasks` is `[]`

### Requirement: Clearing, deleting and resetting

`clear` SHALL remove a task's start and last run and keep its log. `delete` SHALL remove the task and its log. `reset` SHALL remove every task and keep every log entry, without asking.

#### Scenario: Reset

- **WHEN** `reset` runs
- **THEN** `status` lists no tasks
- **AND** `logs` still lists the earlier runs
