//ff:func feature=parse type=walker control=sequence
//ff:what 디렉토리를 재귀 순회하며 지정 확장자 파일 경로 목록 반환 (.ffignore 적용)
package walk

import (
	"os"
	"path/filepath"
	"strings"
)

// WalkFiles recursively walks a directory and returns file paths matching the given extension.
// Skips testdata directories and paths excluded by ignorePatterns (.ffignore lines,
// gitignore syntax, relative to root). Excluded directories are not descended into.
func WalkFiles(root string, ext string, ignorePatterns []string) ([]string, error) {
	rules := compileFFIgnore(ignorePatterns)
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && info.Name() == "testdata" {
			return filepath.SkipDir
		}
		if isFFIgnored(root, path, info.IsDir(), rules) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ext) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
