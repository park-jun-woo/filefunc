//ff:func feature=parse type=util control=sequence
//ff:what test: TestReadModulePathScanErr
package parse

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestReadModulePathScanErr(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "go.mod")
	huge := strings.Repeat("x", 128*1024)
	if err := writeTestFile(path, huge); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadModulePath(path); err == nil {
		t.Error("expected scanner error for oversized line")
	}
}
