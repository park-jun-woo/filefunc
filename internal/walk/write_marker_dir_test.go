//ff:func feature=parse type=util control=selection
//ff:what test helper: marker 파일을 임시 디렉토리에 쓰고 경로 반환
package walk

import (
	"os"
	"path/filepath"
	"testing"
)

func writeMarkerDir(t *testing.T, marker string) string {
	t.Helper()
	dir := t.TempDir()
	switch marker {
	case "":
		return dir
	default:
		if err := os.WriteFile(filepath.Join(dir, marker), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
}
