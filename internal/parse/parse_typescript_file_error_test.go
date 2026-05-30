//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseTypeScriptFileError
package parse

import (
	"os/exec"
	"testing"
)

func TestParseTypeScriptFileError(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found, skipping TypeScript parse test")
	}
	root := findTsProjectRoot()
	tf, err := ParseTypeScriptFile("testdata/does_not_exist.ts", root)
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if tf != nil {
		t.Errorf("expected nil TypeScriptFile, got %+v", tf)
	}
}
