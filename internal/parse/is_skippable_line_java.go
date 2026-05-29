//ff:func feature=parse type=util control=sequence
//ff:what Java 어노테이션 파싱 시 건너뛸 수 있는 라인인지 판별
package parse

import "strings"

// IsSkippableLineJava returns true if the line should be skipped during Java annotation parsing.
// Skips empty lines, non-ff comments, package declarations, and import statements.
func IsSkippableLineJava(line string) bool {
	if line == "" {
		return true
	}
	if strings.HasPrefix(line, "//") && !strings.HasPrefix(line, "//ff:") {
		return true
	}
	if strings.HasPrefix(line, "package ") {
		return true
	}
	if strings.HasPrefix(line, "import ") {
		return true
	}
	return false
}
