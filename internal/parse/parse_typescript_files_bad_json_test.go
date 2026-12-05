//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseTypeScriptFilesBadJSON
package parse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseTypeScriptFilesBadJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "node"), []byte("#!/bin/sh\necho not-json\n"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if _, err := ParseTypeScriptFiles([]string{"testdata/simple_func.ts"}, "."); err == nil {
		t.Error("expected error for non-JSON output")
	}
}
