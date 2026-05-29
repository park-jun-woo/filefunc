//ff:func feature=parse type=util control=sequence
//ff:what Rust 파일이 테스트 파일인지 판별 (tests/·benches/ 경로 또는 #[cfg(test)]·#[test])
package parse

import (
	"path/filepath"
	"strings"
)

// isTestFileRust reports whether a Rust file is a test file: it lives under a
// tests/ or benches/ directory, or its source contains a #[cfg(test)] module or
// a #[test] attribute.
func isTestFileRust(path string, src []byte) bool {
	norm := filepath.ToSlash(path)
	if strings.Contains(norm, "/tests/") || strings.Contains(norm, "/benches/") ||
		strings.HasPrefix(norm, "tests/") || strings.HasPrefix(norm, "benches/") {
		return true
	}
	text := string(src)
	return strings.Contains(text, "#[cfg(test)]") || strings.Contains(text, "#[test]")
}
