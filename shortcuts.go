package main

// The keyboard shortcuts, on one screen.
//
// Every accelerator the menus declare is already in the menu bar, but a user
// has to open each menu to find one. DBeaver, DataGrip and TablePlus all put
// the whole list in a window, and it is the first thing a new user looks for.
//
// The list is read from the menu items themselves (setMenu keeps them), so
// adding a menu entry cannot leave this sheet behind: one source, no drift.

import (
	"sort"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"dbstudio-go/internal/persona"
)

// openShortcuts shows the shortcut sheet.
func (app *App) openShortcuts() {
	app.shortcutsOpen = true
	app.invalidate()
}

// shortcutRow is one line of the sheet: the menu it lives under, what it does
// and the keys that do it.
type shortcutRow struct {
	menu, action, keys string
}

// duplicateShortcutCombos 返回被**多个入口**声明的键。
//
// 同一个键被两处声明，只有一个会真正触发（取决于注册顺序）——**静默失效**，
// 运行时看不出来。这个模式来自 TableProGo（它的 shortcuts.ts 用一张表同时
// 驱动处理器与帮助面板，并在启动时断言无重复）。
//
// 返回的键按字母排序，便于测试与日志。
func (app *App) duplicateShortcutCombos() []string {
	seen := map[string]int{}
	for _, r := range app.shortcutRows() {
		if r.keys == "" {
			continue
		}
		seen[r.keys]++
	}
	var out []string
	for keys, n := range seen {
		if n > 1 {
			out = append(out, keys)
		}
	}
	sort.Strings(out)
	return out
}

// shortcutRows walks the menus and collects every item that declares an
// accelerator. Items without one (an action with no keys) are not shortcuts
// and are left out, and the system menus (Edit, Window) carry no label of
// their own.
// 工作台快捷键的纯数据是 DataGrip persona 的一部分，已收进
// internal/persona/shortcuts.go。这里只做 persona → 视图行的形状映射。
// 保留变量名以兼容既有测试与调用点。
var workbenchShortcuts = func() []shortcutRow {
	rows := make([]shortcutRow, 0, len(persona.WorkbenchShortcuts))
	for _, s := range persona.WorkbenchShortcuts {
		rows = append(rows, shortcutRow{menu: s.Group, action: s.Action, keys: s.Keys})
	}
	return rows
}()

func (app *App) shortcutRows() []shortcutRow {
	var out []shortcutRow
	for _, m := range app.menuItems {
		if m.Submenu == nil {
			continue
		}
		for _, it := range m.Submenu {
			if it.Accelerator == "" || it.Label == "" {
				continue
			}
			out = append(out, shortcutRow{menu: m.Label, action: it.Label, keys: it.Accelerator})
		}
	}
	return append(out, workbenchShortcuts...)
}

// shortcutsView draws the sheet: the menus as sections, each item a row of
// what it does and the keys that do it, the keys in a keycap so they read as
// keys rather than as prose.
func (app *App) shortcutsView(c *ui.Context) {
	if !app.shortcutsOpen {
		return
	}
	t := c.Theme()
	ui.Modal(c, &app.shortcutsOpen, func() {
		ui.Column(c).Gap(8).Padding(12).Width(640).Height(520).
			Background(t.Surface).Radius(10).Border(1, t.Border).
			Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Keyboard Shortcuts").FontSize(13).Bold()
					ui.Spacer(c)
					if ui.Button(c, "Close").Clicked() {
						app.shortcutsOpen = false
					}
				})
				ui.Text(c, "Every key the app answers to — menus and editor.").
					FontSize(10).TextColor(t.TextMuted).SingleLine()
				ui.Scroll(c).Grow(1).FillWidth().KeepScrollbars(true).Children(func() {
					rows := app.shortcutRows()
					if len(rows) == 0 {
						ui.Text(c, "No shortcuts yet").FontSize(10).TextColor(t.TextMuted).SingleLine()
						return
					}
					group := ""
					for _, r := range rows {
						if r.menu != group {
							group = r.menu
							ui.Text(c, group).FontSize(11).Bold().TextColor(t.Accent).
								Padding(0, 0, 4, 0).SingleLine()
						}
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Text(c, r.action).FontSize(10).SingleLine().FillWidth()
							ui.Text(c, r.keys).FontSize(10).TextColor(t.TextMuted).
								Padding(1, 4).BorderWidth(1).BorderColor(t.Border)
						})
					}
				})
			})
	})
}

var _ = mygo.Separator
