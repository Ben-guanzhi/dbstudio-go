package persona

import "strings"

// PaletteEntry is one connection-colour choice: a stable key and its label.
// 只有 key/label 是 persona 的纯数据；实际颜色是 mygo 的 ui.Color，属于渲染，
// 留在主包的 conncolor.go，不进本包（守门测试会拒绝 mygo import）。
type PaletteEntry struct {
	Key   string
	Label string
}

// Palette is the offered colours in picker order. The hues themselves live in
// the host (they are mygo types); the order and the label semantics belong to
// the DataGrip persona and are what must stay stable across hosts.
var Palette = []PaletteEntry{
	{Key: "", Label: "none"},
	{Key: "red", Label: "red (production)"},
	{Key: "amber", Label: "amber (staging)"},
	{Key: "green", Label: "green (local)"},
	{Key: "blue", Label: "blue"},
	{Key: "purple", Label: "purple"},
}

// ConnDot is the glyph a coloured connection is marked with. A square, not the
// status bar's circle: two round dots meaning different things in one window
// is a puzzle.
const ConnDot = "■"

// LockGlyph marks a read-only connection in the navigator and status bar.
const LockGlyph = "🔒"

// HasColor reports whether key names a real palette colour (as opposed to the
// empty "none" key).
func HasColor(key string) bool {
	if key == "" {
		return false
	}
	for _, e := range Palette {
		if e.Key == key {
			return true
		}
	}
	return false
}

// ColorLabel is the palette key's label, for the picker and for messages.
func ColorLabel(key string) string {
	for _, e := range Palette {
		if e.Key == key {
			return e.Label
		}
	}
	return key
}

// ColorLabels is the picker's labels in palette order.
func ColorLabels() []string {
	out := make([]string, len(Palette))
	for i, e := range Palette {
		out[i] = e.Label
	}
	return out
}

// ColorOfLabel turns a picker label back into the key.
func ColorOfLabel(label string) string {
	for _, e := range Palette {
		if e.Label == label {
			return e.Key
		}
	}
	return ""
}

// Mark composes a connection's display name with its colour and lock glyph,
// e.g. "■ prod 🔒" reads as "this window can only read production".
//
// 这是纯字符串拼装，不含 mygo 类型：调用方先问 HasColor，再把结果传进来。
func Mark(name string, colored, readOnly bool) string {
	mark := name
	if colored {
		mark = ConnDot + " " + mark
	}
	if readOnly {
		mark += " " + LockGlyph
	}
	return mark
}

// Keys returns the palette keys in order, useful for tests and persistence.
func Keys() []string {
	out := make([]string, len(Palette))
	for i, e := range Palette {
		out[i] = e.Key
	}
	return out
}

// Contains is a small helper used by persistence validation: it reports whether
// key is one of the declared palette keys (including the empty "none" key).
func Contains(key string) bool {
	for _, k := range Keys() {
		if strings.EqualFold(k, key) {
			return true
		}
	}
	return false
}
