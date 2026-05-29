//ff:func feature=parse type=util control=sequence
//ff:what Rust 어노테이션 파싱 시 건너뛸 수 있는 라인인지 판별 (doc 주석, attribute, use 문, 공백)
package parse

import "strings"

// IsSkippableLineRust returns true if the line should be skipped during Rust annotation parsing.
// Skips empty lines, doc comments (/// and //!), attributes (#[...] and #![...]),
// non-ff line comments, and use declarations.
func IsSkippableLineRust(line string) bool {
	if line == "" {
		return true
	}
	if strings.HasPrefix(line, "#[") || strings.HasPrefix(line, "#![") {
		return true
	}
	if strings.HasPrefix(line, "//") && !strings.HasPrefix(line, "//ff:") {
		return true
	}
	if strings.HasPrefix(line, "use ") || strings.HasPrefix(line, "pub use ") {
		return true
	}
	return false
}
