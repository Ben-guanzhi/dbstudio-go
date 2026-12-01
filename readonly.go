package main

// Read-only mode: a lock on a connection, not a reminder.
//
// A production connection is worth a switch that refuses to change anything —
// not a dialogue that can be clicked through, but a refusal. It is what
// DataGrip's read-only connection does, and it is the only thing that helps when
// the dangerous keystroke is a paste.
//
// The lock is checked where the work would happen, not where it is typed:
//
//   - a script that would write is refused before it reaches the driver;
//   - the grid never becomes a working copy, so a cell cannot be edited and
//     Commit is never offered;
//   - an import is refused, as are the row actions.
//
// The classification is deliberately conservative: a driver's CALL or EXEC may
// write, so on a locked connection it is refused with the reason (a stored
// procedure that only reads can be run by unlocking). It reads the first keyword
// of each statement, skipping comments, and treats a WITH… statement as a write
// when it carries INSERT/UPDATE/DELETE/MERGE, since a data-modifying CTE is a
// write whatever its first word says.
//
// The lock is per connection and saved with it. The toolbar's switch flips the
// session's lock and writes the choice back to the connection, so a connection
// that was locked stays locked on the next launch — a lock that resets is not a
// lock.

import (
	"github.com/egoist/mygo/ui"

	"dbstudio-go/internal/persona"
)

// 只读判定表与分类逻辑属于 DataGrip persona，已收进 internal/persona。
// 主包只做薄转发（硬规则：禁止把 persona 判定散落重复）。
func writeStatement(stmts []string) string { return persona.WriteStatement(stmts) }

// readOnly reports whether the open connection is locked against writes.
func (app *App) readOnly() bool { return app.open && app.readOnlyOn }

// refuseWrite turns a would-be write away with a status the user can act on: the
// statement, why it was refused, and how to unlock.
func (app *App) refuseWrite(stmt string) {
	app.errMsg = "Read-only connection: " + firstLine(stmt) + " was not run"
	app.status = "Blocked by read-only mode — unlock with the toolbar's lock"
	app.invalidate()
}

// readOnlyView draws the toolbar's lock switch when a connection can be locked:
// a pressed lock means writes are refused.
func (app *App) readOnlyView(c *ui.Context) {
	if !app.open {
		return
	}
	t := c.Theme()
	label := "Writable"
	ink := t.TextMuted
	if app.readOnlyOn {
		label = "Read-only"
		ink = t.Accent
	}
	if ui.Toggle(c, &app.readOnlyOn, label).Changed() {
		app.setReadOnly(app.readOnlyOn)
	}
	_ = ink
}

// setReadOnly turns the lock on or off for this session and saves the choice
// with the connection, so it survives a restart.
func (app *App) setReadOnly(on bool) {
	app.readOnlyOn = on
	conn := app.conn
	conn.ReadOnly = on
	app.conn = conn
	if app.store != nil && conn.Name != "" {
		// The same connection, with the lock's state. Saving the whole record is
		// what keeps the two in step.
		if err := app.store.Upsert(conn); err != nil {
			app.errMsg = "Could not save the read-only setting: " + err.Error()
		}
	}
	if on {
		app.status = "Read-only: statements that write are refused"
	} else {
		app.status = "Writable: this connection can change data"
	}
	app.refreshTitle()
	app.invalidate()
}
