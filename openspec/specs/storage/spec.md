# Storage Specification

## Purpose

Where the database lives, what opening it does to an existing file, how several processes share it, and how long run history is kept.

## Requirements

### Requirement: Which database is used

The database path SHALL come from `--db-path`, else `LASTRUN_DB_PATH`, else `db_path` in the user's config file, else `lastrun/data.db` in the platform's data directory. A config file that is missing or isn't valid JSON MUST be treated as empty.

#### Scenario: Flag and config both set

- **WHEN** the config file names one database and `--db-path` another
- **THEN** the one from `--db-path` is used

### Requirement: No setup

Running a command SHALL create the database, its directory and its tables when they don't exist. The config file MUST NOT be created until the user changes the database location.

#### Scenario: First run

- **WHEN** `start` runs on a machine without a database
- **THEN** the database is created and the task recorded

### Requirement: Old databases keep working

Opening a database made by an earlier version SHALL bring its tables up to date in place and MUST keep every row.

#### Scenario: A database without thresholds

- **WHEN** a database whose tasks have no threshold column is opened
- **THEN** the column is added and the tasks are unchanged

### Requirement: Timestamps

Every timestamp SHALL be stored as RFC 3339 text in UTC with a `+00:00` offset, so that stored values sort in time order as text.

#### Scenario: A machine in another time zone

- **WHEN** a task finishes on a machine whose local time is not UTC
- **THEN** the stored time is in UTC
- **AND** `logs` shows it in local time

### Requirement: Several processes at once

A command that finds the database locked by another process SHALL wait up to 5 seconds for it before failing.

#### Scenario: Two cron jobs finish together

- **WHEN** two `done` commands run at the same moment
- **THEN** both are recorded

### Requirement: Log retention

Every `done` SHALL delete the log entries, of every task, that are older than the retention period: 30 days unless `set-retention` or the settings editor says otherwise. A retention of `off` or `0` MUST turn that cleanup off, and a negative one MUST be refused.

#### Scenario: Default retention

- **WHEN** `done` runs and an entry is 31 days old
- **THEN** that entry is deleted

#### Scenario: Cleanup off

- **WHEN** retention is `off` and `done` runs
- **THEN** no entry is deleted

#### Scenario: A negative retention

- **WHEN** `set-retention -- -5d` runs
- **THEN** it fails and the retention stays as it was

### Requirement: Copies never overwrite

Copying the database SHALL work while it is in use, and MUST fail when the destination already exists.

#### Scenario: Exporting over a file

- **WHEN** an export names a file that exists
- **THEN** it fails and the file is untouched
