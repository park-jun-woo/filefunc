//ff:func feature=parse type=util control=sequence
//ff:what test: TestWalkFiles
package walk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWalkFiles(t *testing.T) {
	dir := t.TempDir()
	mk := func(rel, content string) {
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	mk("src/main.go", "package main")
	mk("src/util.txt", "x")
	mk("testdata/skip.go", "package td")
	mk("vendor/dep.go", "package v")

	mk("src/ignored.go", "package main")

	files, err := WalkFiles(dir, ".go", []string{"vendor/", "ignored.go"})
	if err != nil {
		t.Fatalf("WalkFiles failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 .go file (testdata, vendor, ignored.go skipped), got %d: %v", len(files), files)
	}

	// nonexistent root surfaces the walk error path
	if _, err := WalkFiles(filepath.Join(dir, "does-not-exist"), ".go", nil); err == nil {
		t.Fatal("expected error for nonexistent root, got nil")
	}
}
