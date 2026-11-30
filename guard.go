package main

import (
	"github.com/egoist/mygo/ui"

	"dbstudio-go/internal/persona"
)

// guard.go —— DataGrip 破坏性语句守卫（收敛自原 guard.go）。
//
// 纯判定与确认弹窗属于 DataGrip persona，已收敛到 internal/persona；这里只做
// App/UI 调用的薄转发（硬规则：禁止把 persona 逻辑散落重复）。

// riskyStatement 返回一条脚本的危险说明（DataGrip 询问文案），或空串表示不危险。
func riskyStatement(stmts []string) string {
	return persona.RiskyStatement(stmts)
}

// confirmView draws the question. Running it goes ahead with the statement that
// was shown, which is what the user agreed to; Cancel drops it.
func (app *App) confirmView(c *ui.Context) {
	cr := &app.confirm
	if !cr.Open {
		return
	}
	t := c.Theme()
	ui.Modal(c, &cr.Open, func() {
		ui.Column(c).Gap(10).Padding(12).Width(620).Height(320).
			Background(t.Surface).Radius(10).Border(1, t.Border).
			Children(func() {
				ui.Text(c, "Run this statement?").FontSize(13).Bold()
				ui.Text(c, cr.Why).TextColor(t.Danger).FontSize(11).Wrap()
				ui.Scroll(c).Grow(1).FillWidth().KeepScrollbars(true).Children(func() {
					ui.Text(c, cr.SQL).FontSize(11).Wrap()
				})
				ui.Row(c).Gap(8).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "Cancel").Clicked() {
						cr.Open = false
						app.status = "Cancelled"
						app.invalidate()
					}
					// The destructive action is not the primary button: the
					// enter key must not be the way into it.
					if ui.Button(c, "Run anyway").Clicked() {
						again := cr.Again
						cr.Open = false
						app.invalidate()
						if again != nil {
							again()
						}
					}
				})
			})
	})
}
