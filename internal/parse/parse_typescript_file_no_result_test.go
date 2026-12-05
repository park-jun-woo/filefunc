//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseTypeScriptFileNoResult
package parse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseTypeScriptFileNoResult(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "node"), []byte("#!/bin/sh\necho '[]'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	tf, err := ParseTypeScriptFile("testdata/simple_func.ts", ".")
	if err == nil {
		t.Fatal("expected error when parser returns no result")
	}
	if tf != nil {
		t.Errorf("expected nil TypeScriptFile, got %+v", tf)
	}
}
