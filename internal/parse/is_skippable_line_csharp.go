//ff:func feature=parse type=util control=sequence
//ff:what C# 어노테이션 파싱 시 건너뛸 수 있는 라인인지 판별
package parse

import "strings"

// IsSkippableLineCSharp returns true if the line should be skipped during C# annotation parsing.
// Skips empty lines, non-ff comments, and using directives.
func IsSkippableLineCSharp(line string) bool {
	if line == "" {
		return true
	}
	if strings.HasPrefix(line, "//") && !strings.HasPrefix(line, "//ff:") {
		return true
	}
	if strings.HasPrefix(line, "using ") || strings.HasPrefix(line, "global using ") {
		return true
	}
	return false
}
