//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test helper: git 대조 시험용 파일 트리를 디렉토리에 만든다
package walk

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGitParityTree(t *testing.T, dir string) {
	t.Helper()
	for _, rel := range ffignoreGitTree() {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
