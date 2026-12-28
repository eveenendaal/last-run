# Commands Specification

## Purpose

What the `lastrun` command line promises to the scripts and cron jobs that call it: exit statuses, what is printed and when, how durations are written, and which commands ask first.

## Requirements

### Requirement: check answers with its exit status

`check` SHALL exit 0 when the task finished less than the threshold ago, and 1 when it finished that long ago or longer. A task that does not exist, or that has never been marked done, MUST count as due.

#### Scenario: Ran recently

- **WHEN** a task finished 2 hours ago and `check --duration 24h` runs
- **THEN** it exits 0

#### Scenario: Overdue

- **WHEN** a task finished 2 hours ago and `check --duration 1h` runs
- **THEN** it exits 1

#### Scenario: Unknown task

- **WHEN** `check` runs for an ID that was never recorded
- **THEN** it exits 1
- **AND** no task is created

### Requirement: Due is not an error

A due task SHALL be reported as an ordinary status line and exit status 1, and MUST NOT print an error.

#### Scenario: Quiet check in cron

- **WHEN** `lastrun --quiet check` runs for a due task
- **THEN** nothing is printed on stdout or stderr
- **AND** it exits 1

### Requirement: Failures go to stderr

Every failure SHALL exit 1 with a message on stderr, with or without `--quiet`. A failed `check` therefore exits with the same status as a due one, and only stderr tells them apart.

#### Scenario: A mistyped threshold

- **WHEN** `lastrun --quiet check --id backup --duration soon` runs
- **THEN** it exits 1
- **AND** stderr says the duration is invalid

### Requirement: Threshold remembered

`check` SHALL store its threshold on a task that has finished at least once since it was last started, replacing the previous one, so the status views can tell when that task is due. A threshold for any other task MUST NOT be stored.

#### Scenario: Status after a check

- **WHEN** `check --duration 1h` runs for a task that finished 2 hours ago
- **THEN** `status` shows the task as due

### Requirement: Task IDs

`start`, `done`, `check`, `clear` and `delete` SHALL fail without `--id`. `start` and `done` SHALL create a task that does not exist. `clear` and `delete` of a task that does not exist SHALL say so and exit 0.

#### Scenario: First use of an ID

- **WHEN** `start --id backup` runs and there is no task `backup`
- **THEN** the task is created and started

#### Scenario: Deleting nothing

- **WHEN** `delete --id backup` runs and there is no task `backup`
- **THEN** it exits 0

### Requirement: Quiet mode

`--quiet` SHALL suppress informational output, the `logs` table and the `status --json` snapshot included, whether it stands before or after the subcommand. It MUST NOT change an exit status, hide an error or hide the question `archive` asks.

#### Scenario: Quiet after the subcommand

- **WHEN** `lastrun logs --quiet` runs
- **THEN** nothing is printed and it exits 0

### Requirement: Duration format

A duration SHALL be a whole number followed by `h`, `d`, `w` or `m`: hours, days, weeks and months of 30 days. A number without a unit, any other unit, or a negative number MUST be refused.

#### Scenario: Months

- **WHEN** a duration of `3m` is given
- **THEN** it means 90 days, not 3 minutes

#### Scenario: No unit

- **WHEN** a duration of `24` is given
- **THEN** the command fails and names the accepted units

### Requirement: Archive asks first

`archive` SHALL say how many log entries it would delete and ask before deleting them, unless `--yes` is given. Any answer other than `y` or `yes` MUST delete nothing.

#### Scenario: No one to answer

- **WHEN** `archive` runs without `--yes` and stdin is empty
- **THEN** nothing is deleted and it exits 0
