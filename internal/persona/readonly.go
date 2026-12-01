package persona

import (
	"strings"

	"dbstudio-go/internal/sqltokens"
)

// WriteKeywords are the first keywords that make a statement a write: DML, DDL,
// privilege changes, and the call forms that may do any of them.
//
// 这是 DataGrip persona 的「只读连接」判定表——纯数据，不含 UI、连接或凭据语义。
var WriteKeywords = map[string]bool{
	"INSERT": true, "UPDATE": true, "DELETE": true, "REPLACE": true, "MERGE": true,
	"CREATE": true, "ALTER": true, "DROP": true, "TRUNCATE": true, "RENAME": true,
	"GRANT": true, "REVOKE": true,
	"CALL": true, "EXEC": true, "EXECUTE": true,
	"COPY": true, "LOAD": true, "VACUUM": true, "ANALYZE": true,
	"ATTACH": true, "DETACH": true,
}

// WriteStatement reports the first statement of a script that would change
// something, or "" when the script only reads.
func WriteStatement(stmts []string) string {
	for _, stmt := range stmts {
		kw := FirstKeyword(stmt)
		if WriteKeywords[kw] {
			return stmt
		}
		if kw == "WITH" || kw == "SELECT" {
			// A data-modifying CTE is still a write: WITH x AS (...) DELETE ...
			// has a SELECT's first word and a DELETE's effect.
			if ModifyingCTE(stmt) {
				return stmt
			}
		}
	}
	return ""
}

// ModifyingCTE reports whether a WITH/SELECT statement carries a data-changing
// keyword outside its literals and comments.
func ModifyingCTE(stmt string) bool {
	clean := strings.ToUpper(sqltokens.StripSQLLIterators(stmt))
	for _, kw := range []string{"INSERT", "UPDATE", "DELETE", "MERGE"} {
		if ContainsWord(clean, kw) {
			return true
		}
	}
	return false
}

// ContainsWord reports whether s holds kw as a whole word.
func ContainsWord(s, kw string) bool {
	for i := 0; i+len(kw) <= len(s); i++ {
		if s[i:i+len(kw)] != kw {
			continue
		}
		if i > 0 && sqltokens.IsWordByte(s[i-1]) {
			continue
		}
		if i+len(kw) < len(s) && sqltokens.IsWordByte(s[i+len(kw)]) {
			continue
		}
		return true
	}
	return false
}
