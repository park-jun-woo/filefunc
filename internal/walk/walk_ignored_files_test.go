//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test helper: .ffignore를 적용한 WalkFiles가 돌려주지 않은 트리 파일 집합을 구한다
package walk

import (
	"path/filepath"
	"testing"
)

func walkIgnoredFiles(t *testing.T, workTree string, patterns []string) map[string]bool {
	t.Helper()
	files, err := WalkFiles(workTree, "", patterns)
	if err != nil {
		t.Fatalf("WalkFiles: %v", err)
	}
	ignored := map[string]bool{}
	for _, rel := range ffignoreGitTree() {
		ignored[rel] = true
	}
	for _, f := range files {
		rel, _ := filepath.Rel(workTree, f)
		delete(ignored, filepath.ToSlash(rel))
	}
	return ignored
}
