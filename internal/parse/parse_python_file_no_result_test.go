//ff:func feature=parse type=util control=sequence
//ff:what test: TestParsePythonFileNoResult
package parse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePythonFileNoResult(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "python3"), []byte("#!/bin/sh\necho '[]'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	pf, err := ParsePythonFile("testdata/simple_func.py")
	if err == nil {
		t.Fatal("expected error when interpreter returns no result")
	}
	if pf != nil {
		t.Errorf("expected nil PythonFile, got %+v", pf)
	}
}
