package persona

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPersonaStaysPure 是架构守门测试：persona 包只承载 DataGrip 的纯数据与
// 纯判定，不能把 UI 渲染类型（mygo）、内核私有路径或连接/凭据语义拖进来。
// 一旦有人为了省事把 store/session/theme 搬进来，这条测试会先变红。
func TestPersonaStaysPure(t *testing.T) {
	forbidden := []string{
		"github.com/egoist/mygo",
		"github.com/Ben-guanzhi/dbcore/",
		"internal/keyring",
		"internal/store",
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range forbidden {
			if strings.Contains(string(raw), f) {
				t.Errorf("%s imports forbidden %q; persona must stay a pure decision/data package", name, f)
			}
		}
	}
}

func TestWriteStatement(t *testing.T) {
	cases := []struct {
		stmts []string
		want  string
	}{
		{[]string{"SELECT 1"}, ""},
		{[]string{"SELECT 1", "UPDATE t SET a=1"}, "UPDATE t SET a=1"},
		{[]string{"WITH x AS (SELECT 1) DELETE FROM t"}, "WITH x AS (SELECT 1) DELETE FROM t"},
		{[]string{"WITH x AS (SELECT 'delete') SELECT * FROM x"}, ""},
		{[]string{"CALL do_work()"}, "CALL do_work()"},
	}
	for _, c := range cases {
		if got := WriteStatement(c.stmts); got != c.want {
			t.Errorf("WriteStatement(%v) = %q, want %q", c.stmts, got, c.want)
		}
	}
}

func TestRiskyStatement(t *testing.T) {
	cases := map[string]bool{
		"DROP TABLE t":                true,
		"TRUNCATE TABLE t":            true,
		"DELETE FROM t":               true,
		"DELETE FROM t WHERE id=1":    false,
		"UPDATE t SET a=1":            true,
		"UPDATE t SET a=1 WHERE id=1": false,
		"SELECT 'DROP TABLE x'":       false,
		"/* note */ DROP TABLE t":     true,
	}
	for sqlText, want := range cases {
		got := RiskyStatement([]string{sqlText}) != ""
		if got != want {
			t.Errorf("RiskyStatement(%q) risky=%v, want %v", sqlText, got, want)
		}
	}
}

func TestHasWhere(t *testing.T) {
	if !HasWhere("DELETE FROM t WHERE id=1") {
		t.Error("WHERE should be detected")
	}
	if HasWhere("DELETE FROM t -- WHERE id=1") {
		t.Error("WHERE in a comment must not count")
	}
	if HasWhere("DELETE FROM t SOMEWHERE=1") {
		t.Error("WHERE inside a larger word must not count")
	}
}

func TestPalette(t *testing.T) {
	if len(Palette) != 6 {
		t.Fatalf("palette entries = %d, want 6", len(Palette))
	}
	if !HasColor("red") || HasColor("") {
		t.Error("HasColor should accept a real key and reject the empty one")
	}
	if got := ColorLabel("green"); got != "green (local)" {
		t.Errorf("ColorLabel(green) = %q", got)
	}
	if got := ColorOfLabel("amber (staging)"); got != "amber" {
		t.Errorf("ColorOfLabel = %q", got)
	}
}

func TestMark(t *testing.T) {
	cases := []struct {
		name    string
		colored bool
		locked  bool
		want    string
	}{
		{"local", false, false, "local"},
		{"prod", true, false, "■ prod"},
		{"prod", true, true, "■ prod 🔒"},
		{"dev", false, true, "dev 🔒"},
	}
	for _, c := range cases {
		if got := Mark(c.name, c.colored, c.locked); got != c.want {
			t.Errorf("Mark(%q,%v,%v) = %q, want %q", c.name, c.colored, c.locked, got, c.want)
		}
	}
}

func TestWorkbenchShortcuts(t *testing.T) {
	if len(WorkbenchShortcuts) != 9 {
		t.Errorf("workbench shortcuts = %d, want 9", len(WorkbenchShortcuts))
	}
	for _, s := range WorkbenchShortcuts {
		if s.Keys == "" || s.Action == "" || s.Group != "Workbench" {
			t.Errorf("incomplete shortcut: %+v", s)
		}
	}
	// Cmd+Enter must not be duplicated: the Run Query menu owns it.
	for _, s := range WorkbenchShortcuts {
		if strings.Contains(s.Keys, "CmdOrCtrl+Enter") {
			t.Errorf("duplicate execute shortcut in persona: %+v", s)
		}
	}
}
