// Package sqltokens holds SQL text-token helpers shared by dbstudio's editor
// and its DataGrip persona guard: literal/comment stripping for offset safety,
// and identifier-char word-boundary tests. Kept here (not duplicated in each
// consumer) so completion, rename and the guard agree on one notion of a token
// boundary — hard rule: no copied semantics between layers.
package sqltokens

import (
	"strings"
	"unicode"
)

// stripSQLLiterators blanks 字符串、引用标识符与注释 span 的字符（保留长度，
// 偏移仍对应原串），使字面量内的关键字不被当作子句。导出供 completion/rename/guard 共用。
func StripSQLLIterators(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '-' && i+1 < len(s) && s[i+1] == '-':
			for i < len(s) && s[i] != '\n' {
				b.WriteByte(' ')
				i++
			}
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			for i < len(s) {
				if s[i] == '*' && i+1 < len(s) && s[i+1] == '/' {
					b.WriteByte(' ')
					b.WriteByte(' ')
					i += 2
					break
				}
				b.WriteByte(' ')
				i++
			}
		case c == '\'' || c == '"':
			q := c
			b.WriteByte(' ')
			i++
			for i < len(s) {
				if s[i] == q {
					if i+1 < len(s) && s[i+1] == q {
						b.WriteByte(' ')
						b.WriteByte(' ')
						i += 2
						continue
					}
					b.WriteByte(' ')
					i++
					break
				}
				b.WriteByte(' ')
				i++
			}
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// IsWordByte reports whether b is an identifier-character byte (letters, digits,
// underscore, non-ASCII). Used for word-boundary matching of keywords.
func IsWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9') || b == '_' || b >= 0x80
}

// IsWordRune reports whether r is an identifier-character rune (letters, digits,
// underscore, non-ASCII). Used for rune-based word matching in completion scanning.
func IsWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
