//ff:func feature=cli type=util control=sequence
//ff:what test: TestCollectPythonFiles
package cli

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCollectPythonFiles(t *testing.T) {
	files := []model.SourceFile{
		&model.PythonFile{Path: "a.py"},
		&model.GoFile{Path: "b.go"},
		&model.PythonFile{Path: "c.py"},
	}
	result := collectPythonFiles(files)
	if len(result) != 2 {
		t.Fatalf("collectPythonFiles = %d files, want 2", len(result))
	}
	if result[0].Path != "a.py" || result[1].Path != "c.py" {
		t.Errorf("unexpected paths: %q, %q", result[0].Path, result[1].Path)
	}
}
