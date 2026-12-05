//ff:func feature=parse type=loader control=iteration dimension=1
//ff:what .ffignore 파일을 읽어 빈 줄·주석을 뺀 패턴 줄 목록을 반환 (없으면 빈 목록)
//ff:why gitignore 명세대로 앞 공백은 남기고 끝 공백만 지운다(\ 로 이스케이프한 공백은 남김)
package walk

import (
	"os"
	"strings"
)

// ParseFFIgnore reads a .ffignore file and returns its pattern lines in order.
// Blank lines and lines starting with '#' are skipped; unescaped trailing
// spaces are removed. Returns nil if the file doesn't exist.
func ParseFFIgnore(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var patterns []string
	for _, line := range strings.Split(string(data), "\n") {
		line = trimIgnoreTrailingSpaces(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns
}
