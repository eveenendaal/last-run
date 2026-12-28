# Releases: how it is built

`.github/workflows/build.yml` runs on a push to `master` that matches its
`paths:` filter, in four jobs on Ubuntu:

1. `test`: `make test`.
2. `version`: reads the tags and works out the next patch version. The version
   lives in the tags and nowhere else, so deleting them would start again at
   `0.0.1`. That is why pruning keeps them.
3. `build`: cross-compiles every target in one loop with `CGO_ENABLED=0`. One
   Linux runner is enough because SQLite is pure Go
   (see [storage](../storage/design.md)). Add a target to the `targets` list
   there, and to the README's list of binaries.
4. `create-release`: adds `VERSION`, creates the tag and the release, then
   deletes all but the three newest releases.

A change to any workflow file releases too, a Dependabot update of an action
included.

`.github/workflows/test.yml` runs on every pull request. It must not get a
`paths:` filter: `test` is a required check on `master`, and a pull request it
doesn't report on can never be merged. Branch protection is set outside this
repository, in `terraform-base`, so renaming the job means changing it there
too.

`main.version` is set with `-ldflags "-X main.version=…"`. In the `Makefile`,
`VERSION` is `RELEASE_VERSION` when set, else the latest tag, else `dev`.

`make install` builds with `go build -o` rather than `go install`, because
`go install` at the root would name the binary after the module: `last-run`
instead of `lastrun`.

`.github/dependabot.yml` asks for one grouped pull request a month for Go
modules and one for actions.
