package persona

import (
	"strings"

	"dbstudio-go/internal/sqltokens"
)

// 包 persona —— DataGrip 破坏性语句守卫面（收敛自 dbstudio/guard.go）。
//
// 只承载与「DataGrip 守卫」直接相关的纯判定逻辑：关键字识别、注释/空白剥离、
// WHERE 子句判定、危险原因文案、只读分类关键字。共享工具（stripSQLLiterators /
// isWordByte / isWordRune）上移到 internal/sqltokens，由 completion/rename/守卫
// 共同引用，禁止复制语义（硬规则）。主包 guard.go 通过薄转发调用本包。

// ConfirmRun 是 DataGrip 破坏性语句确认弹窗的数据结构。why 是危险原因，
// sql 是待确认的语句，again 是「用户确认后执行原动作」的回调（由主包调用点注入）。
type ConfirmRun struct {
	Open  bool   `json:"open,omitempty"`
	Why   string `json:"why,omitempty"`
	SQL   string `json:"sql,omitempty"`
	Again func()
}

// StripLeadingTrivia 丢弃语句开头的空白、-- 注释与 /* */ 注释及开括号，
// 使 `/* note */ DROP TABLE t` 仍识别为 DROP。
func StripLeadingTrivia(s string) string {
	for {
		s = strings.TrimLeft(s, " \t\r\n(")
		switch {
		case strings.HasPrefix(s, "--"):
			if i := strings.IndexByte(s, '\n'); i >= 0 {
				s = s[i+1:]
				continue
			}
			return ""
		case strings.HasPrefix(s, "/*"):
			if i := strings.Index(s, "*/"); i >= 0 {
				s = s[i+2:]
				continue
			}
			return ""
		}
		return s
	}
}

// FirstKeyword 返回语句的首个关键字（大写，跳过空白/注释/括号），用于
// readonly.go 的只读守卫分类与守卫判定。
func FirstKeyword(stmt string) string {
	s := StripLeadingTrivia(stmt)
	end := strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_')
	})
	if end < 0 {
		end = len(s)
	}
	return strings.ToUpper(s[:end])
}

// RiskyStatement 返回一条脚本的危险说明（DataGrip 询问文案），或空串表示不危险。
// 危险判定：DROP/TRUNCATE/DELETE(无WHERE)/UPDATE(无WHERE)。
func RiskyStatement(stmts []string) string {
	for _, stmt := range stmts {
		switch FirstKeyword(stmt) {
		case "DROP":
			return "This statement drops an object. It cannot be undone."
		case "TRUNCATE":
			return "This statement empties a table without keeping the rows."
		case "DELETE":
			if !HasWhere(stmt) {
				return "This DELETE has no WHERE clause: it deletes every row."
			}
		case "UPDATE":
			if !HasWhere(stmt) {
				return "This UPDATE has no WHERE clause: it updates every row."
			}
		}
	}
	return ""
}

// HasWhere 报告语句在字符串字面量与注释之外是否带 WHERE 子句：字面量里的
// "where" 不算。WHERE/词边界判定复用共享工具（sqltokens）。
func HasWhere(stmt string) bool {
	upper := strings.ToUpper(sqltokens.StripSQLLIterators(stmt))
	for i := 0; i+5 <= len(upper); i++ {
		if upper[i:i+5] != "WHERE" {
			continue
		}
		before := i == 0 || !sqltokens.IsWordByte(upper[i-1])
		after := i+5 == len(upper) || !sqltokens.IsWordByte(upper[i+5])
		if before && after {
			return true
		}
	}
	return false
}
