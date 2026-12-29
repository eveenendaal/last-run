# Interactive views: how it is built

Both views are Bubble Tea programs on the alternate screen, drawn with Lip
Gloss. Every key is in the [README](../../../README.md) and in the view's own
`?` overlay, which lists `allShortcuts`: change the key handler,
`allShortcuts` and the README together.

- `internal/tui/tui.go` (state, keys, sorting) and `internal/tui/view.go`
  (drawing): `RunTUI`, the status view.
- `internal/settings/settings.go`: `RunSettingsTUI`, the settings editor.
- `internal/tuiutil/tuiutil.go`: what they share. `Panel`, `RenderControls`,
  `RenderHelpModal`, `CenteredBox`, `PlaceOverlay`, `Fit`.

## Status view

A tick every `refreshInterval` (250 ms) reloads the tasks, or the open history,
from the database. A failed reload stores the error in `model.err` and quits,
and `RunTUI` returns it, so it is printed after the screen is restored.

`restoreCursor` and `refreshHistory` keep the selection by ID and by raw end
time, not by position. The history deletes by that raw string too: see
[storage](../storage/design.md).

`statusOrder` ranks the status column: ok, running, due, unknown. Rows are
green when ok, white when ok without a threshold to judge by, yellow when
running, red when due and blue when unknown. A descending sort is the
ascending one reversed.

The page size for PgUp and PgDn is set while drawing (`renderTable`,
`renderHistory`), from the height of the panel.

`Panel` cuts its content at the panel's height, so both tables draw only the
rows that fit, from an offset that `tuiutil.Scroll` moves just far enough to
keep the selection in view.

## Settings editor

`model.state` is the list, an edit, or the choice after a new location.
`editKey` is the setting being edited, or `_export` or `_import`, which are not
settings but use the same line editor.

`reload` adds two rows that aren't in the `settings` table: `log_retention`
as `30d` when nothing is stored, and `db_location` with the path that is open.
`save` sends `log_retention` through `db.SetLogRetention`. Give a new setting
that needs checking a case there, or it is stored as typed.

`migrate` removes an existing target first, because `VACUUM INTO` refuses to
overwrite. If the copy then fails, the old file is already gone.

The line editor takes one character at a time (`len(msg.Runes) == 1`), so
pasted text, which arrives as one message, is ignored. Paths are used exactly
as typed. See "Location" in [storage](../storage/design.md).

`--db-path` and `LASTRUN_DB_PATH` win over the location saved here, and the
editor doesn't say so.

## Drawing

Measure and cut styled text with `charmbracelet/x/ansi` (`Fit`,
`ansi.StringWidth`), never with `len`: the strings carry escape codes. `View`
returns nothing until the first window size arrives. `PlaceOverlay` lays a box
over the finished screen line by line.

The tests drive the models without a terminal: they call the key handlers and
check `View` output. `TestViewRendersAllStates` and `TestViewSmallTerminal` in
`internal/tui/view_test.go` cover every state and a tiny window.
