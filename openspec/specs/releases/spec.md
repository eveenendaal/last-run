# Releases Specification

## Purpose

How a change on `master` becomes a published version with binaries for every platform, and what a pull request has to pass before it gets there.

## Requirements

### Requirement: Release what changed

A push to `master` SHALL publish a release when it changes Go code, the Go module files, the `Makefile` or a workflow. A push that changes only documentation or examples MUST NOT. A manual run SHALL always release.

#### Scenario: Only documentation changed

- **WHEN** a push changes only Markdown files
- **THEN** no release is made

### Requirement: Version numbers

A release SHALL take the highest `v*` tag with its patch number raised by one, and be tagged with it. It MUST NOT raise the minor or major number.

#### Scenario: Next patch

- **WHEN** the highest tag is `v2.3.4`
- **THEN** the release is `v2.3.5`

### Requirement: Tested first

A release SHALL run the test suite before anything is built, and MUST publish nothing when it fails.

#### Scenario: A failing test

- **WHEN** a test fails on `master`
- **THEN** no tag and no release are made

### Requirement: Binaries

A release SHALL contain a static binary for Linux and macOS on amd64 and arm64 and for Windows on amd64, each with a SHA-256 file, and a `VERSION` file. Every binary MUST report the release's version with `--version`.

#### Scenario: Checking a download

- **WHEN** someone downloads `lastrun-linux-arm64`
- **THEN** `lastrun-linux-arm64.sha256` is beside it

### Requirement: Old releases are pruned

The three newest releases SHALL be kept and older ones deleted, with their tags left in place.

#### Scenario: A fourth release

- **WHEN** a fourth release is published
- **THEN** the oldest one is deleted
- **AND** its tag stays

### Requirement: Every pull request is tested

The `test` check SHALL run the tests and a build on every pull request to `master`, whatever it changes.

#### Scenario: A documentation change

- **WHEN** a pull request changes only Markdown files
- **THEN** `test` still runs and reports
