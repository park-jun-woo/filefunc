//ff:func feature=parse type=util control=sequence
//ff:what 디렉토리 내 glob 패턴과 일치하는 파일 존재 여부 확인
package walk

import "path/filepath"

// globExists checks if any file matching the glob pattern exists in the root directory.
func globExists(root, pattern string) bool {
	matches, err := filepath.Glob(filepath.Join(root, pattern))
	if err != nil {
		return false
	}
	return len(matches) > 0
}
