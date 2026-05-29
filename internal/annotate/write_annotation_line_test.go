//ff:func feature=annotate type=util control=sequence
//ff:what test: TestWriteAnnotationLine
package annotate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteAnnotationLine(t *testing.T) {
	dir := t.TempDir()

	// insert a new annotation line
	p1 := filepath.Join(dir, "insert.go")
	os.WriteFile(p1, []byte("//ff:func feature=x\n//ff:what hello\npackage annotate\n"), 0644)
	mod, err := WriteAnnotationLine(p1, "why", "reason")
	if err != nil || !mod {
		t.Fatalf("insert: mod=%v err=%v", mod, err)
	}
	out, _ := os.ReadFile(p1)
	if !strings.Contains(string(out), "//ff:why reason") {
		t.Errorf("insert: missing why line, got %q", out)
	}

	// update an existing annotation line
	mod, err = WriteAnnotationLine(p1, "why", "newreason")
	if err != nil || !mod {
		t.Fatalf("update: mod=%v err=%v", mod, err)
	}
	out, _ = os.ReadFile(p1)
	if !strings.Contains(string(out), "//ff:why newreason") {
		t.Errorf("update: missing updated why, got %q", out)
	}

	// removing with empty value
	mod, err = WriteAnnotationLine(p1, "why", "")
	if err != nil || !mod {
		t.Fatalf("remove: mod=%v err=%v", mod, err)
	}
	out, _ = os.ReadFile(p1)
	if strings.Contains(string(out), "//ff:why") {
		t.Errorf("remove: why line still present, got %q", out)
	}

	// no change when removing non-existent line
	mod, err = WriteAnnotationLine(p1, "why", "")
	if err != nil || mod {
		t.Fatalf("noop: mod=%v err=%v", mod, err)
	}

	// error on missing file
	if _, err := WriteAnnotationLine(filepath.Join(dir, "nope.go"), "why", "x"); err == nil {
		t.Errorf("expected error on missing file")
	}
}
