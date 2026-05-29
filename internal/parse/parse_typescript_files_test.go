//ff:func feature=parse type=util control=sequence
//ff:what test: TestParseTypeScriptFiles
package parse

import (
	"os/exec"
	"testing"
)

func TestParseTypeScriptFiles(t *testing.T) {
	if res, err := ParseTypeScriptFiles(nil, ""); err != nil || res != nil {
		t.Errorf("ParseTypeScriptFiles(nil) = %v, %v; want nil, nil", res, err)
	}

	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not found, skipping TypeScript parse test")
	}

	root := findTsProjectRoot()
	files, err := ParseTypeScriptFiles([]string{"testdata/simple_func.ts", "testdata/with_class.ts"}, root)
	if err != nil {
		t.Fatalf("ParseTypeScriptFiles failed: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("len(files) = %d, want 2", len(files))
	}
	if files[0].Funcs[0] != "greet" {
		t.Errorf("files[0].Funcs = %v, want [greet]", files[0].Funcs)
	}

	if _, err := ParseTypeScriptFiles([]string{"testdata/does_not_exist.ts"}, root); err == nil {
		t.Error("expected error for missing file")
	}
}
