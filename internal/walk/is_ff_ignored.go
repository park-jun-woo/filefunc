//ff:func feature=parse type=util control=sequence
//ff:what 순회 중인 경로를 루트 기준 슬래시 상대 경로로 바꿔 .ffignore 제외 여부를 판별 (루트 자신은 제외하지 않음)
package walk

import "path/filepath"

func isFFIgnored(root string, path string, isDir bool, rules []ignoreRule) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		return false
	}
	return matchFFIgnore(filepath.ToSlash(rel), isDir, rules)
}
