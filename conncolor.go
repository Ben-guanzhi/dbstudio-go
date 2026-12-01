package main

// Connection colours: seeing which server this window is pointed at.
//
// A colour is not decoration here. The expensive mistakes in a SQL client are
// the ones made on the wrong connection — a DROP typed against production
// because the window looked like the staging one. A coloured dot on the
// connection, on the navigator's row and in the status bar answers "which
// server" before the statement is written, which is the only time it helps.
//
// The amber tone is #d97706 (not #f5a524): the lighter amber fails 3:1 on the
// light canvas (2.04), while this one clears both themes (3.19/5.46) — S-04.
// The palette is small and named, not a colour picker: five colours people can
// tell apart, plus none. The keys are what the connection stores, so a saved
// connection keeps its colour across launches and themes.

import (
	"github.com/egoist/mygo/ui"

	"dbstudio-go/internal/persona"
)

// 调色板的 key/label/mark 语义是 DataGrip persona 的纯数据，已收进
// internal/persona/palette.go。这里只保留颜色本身：ui.Color 是 mygo 的
// 渲染类型，按分层约束不得进入 persona 包。

// connColor 保留为测试与渲染侧的兼容视图（key/label 来自 persona，ink 在本包）。
type connColor struct {
	key   string
	label string
	ink   ui.Color
}

// connPalette 是测试与取色共用的兼容入口：顺序与标签来自 persona，颜色在本包填充。
var connPalette = func() []connColor {
	out := make([]connColor, 0, len(persona.Palette))
	for _, e := range persona.Palette {
		ink, _ := paletteInk[e.Key]
		out = append(out, connColor{key: e.Key, label: e.Label, ink: ink})
	}
	return out
}()

// connDot 保留为兼容常量（真实定义已上移到 persona.ConnDot）。
const connDot = persona.ConnDot

var paletteInk = map[string]ui.Color{
	"red":    ui.Hex("#e5484d"),
	"amber":  ui.Hex("#d97706"),
	"green":  ui.Hex("#30a46c"),
	"blue":   ui.Hex("#0091ff"),
	"purple": ui.Hex("#8e4ec6"),
}

// colorInk returns a palette key's colour, and whether it is set.
func colorInk(key string) (ui.Color, bool) {
	ink, ok := paletteInk[key]
	return ink, ok && key != ""
}

// colorLabel is the palette key's label, for the picker and for messages.
func colorLabel(key string) string { return persona.ColorLabel(key) }

// colorLabels are the picker's labels, in palette order.
func colorLabels() []string { return persona.ColorLabels() }

// colorOfLabel turns a picker label back into the key.
func colorOfLabel(label string) string { return persona.ColorOfLabel(label) }

// connectionMark is a connection's name with its colour and lock, as the
// navigator and the status bar show it.
func connectionMark(c Conn) string {
	_, colored := colorInk(c.Color)
	return persona.Mark(c.Name, colored, c.ReadOnly)
}
