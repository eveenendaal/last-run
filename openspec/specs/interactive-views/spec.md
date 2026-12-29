# Interactive Views Specification

## Purpose

What the two full-screen views, `lastrun status` and `lastrun settings`, let someone do, and what they protect: the selection, the history and the database that is open.

## Requirements

### Requirement: Live status

The status view SHALL refresh by itself, so elapsed times tick and changes made by other processes appear. The selection MUST stay on the same task, or the same history entry, for as long as it is listed.

#### Scenario: A job finishes while the view is open

- **WHEN** another process marks a task done
- **THEN** the view shows it without a key press
- **AND** the selected task is still selected

### Requirement: The selection stays in view

When the task table or a history has more rows than fit, it SHALL scroll so
that the selected row is drawn.

#### Scenario: Moving past the bottom

- **WHEN** the last visible row is selected and `j` is pressed
- **THEN** the table scrolls by one row

### Requirement: Sorting

The task table SHALL sort by task, status, duration, elapsed time or last run, in either direction, starting with the column named by `--sort` in ascending order. When ascending by duration or last run, tasks without that value MUST come last.

#### Scenario: Default order

- **WHEN** the view opens without `--sort`
- **THEN** the task that finished longest ago is first
- **AND** tasks that have no last run are at the end

### Requirement: Deleting asks first

Deleting a task or a single history entry SHALL ask for confirmation. Deleting a task MUST delete its history too, and the question says so.

#### Scenario: Declining

- **WHEN** `d` is pressed and the question is answered with `n` or Esc
- **THEN** nothing is deleted

### Requirement: Task history

The history of a task SHALL list its log entries newest first, with the average, shortest and longest run, and the average time between runs once there are two.

#### Scenario: One run

- **WHEN** a task has a single log entry
- **THEN** the run times are shown and no frequency is

### Requirement: Settings are validated

The settings editor SHALL always list the log retention and the database location, stored or not. An invalid retention MUST NOT be saved; the editor stays open on it.

#### Scenario: A mistyped retention

- **WHEN** `soon` is entered as the retention
- **THEN** the edit stays open and the stored value is unchanged

### Requirement: A new location applies from the next run

Changing or importing a database location SHALL only write the user's config file. The running session MUST keep using the database it opened.

#### Scenario: Changing the location

- **WHEN** a new location is chosen and retention is edited afterwards
- **THEN** the retention is saved in the database that was open

### Requirement: Moving to another location

For a path where a file exists, the editor SHALL offer to switch to it or to overwrite it with the current data. For a new path it SHALL offer to copy the current data there or to start empty. An empty path SHALL restore the default location.

#### Scenario: The path is free

- **WHEN** a path without a file is entered
- **THEN** switching is not offered

### Requirement: Export and import

Exporting SHALL write a complete copy of the open database to a new file. Importing SHALL accept only a file that exists, and uses that file itself rather than copying it.

#### Scenario: Importing a missing file

- **WHEN** the path of an import doesn't exist
- **THEN** the editor stays open and the config file is unchanged
