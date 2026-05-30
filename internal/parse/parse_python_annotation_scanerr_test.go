//ff:func feature=parse type=util control=sequence
//ff:what test: TestParsePythonAnnotationScanErr
package parse

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsePythonAnnotationScanErr(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "toolong.py")
	huge := "# ff:what " + strings.Repeat("x", 128*1024)
	if err := os.WriteFile(p, []byte(huge), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ParsePythonAnnotation(p)
	if err == nil {
		t.Fatal("expected scanner error for oversized line")
	}
}
