//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckNoMixedLang
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckNoMixedLang(t *testing.T) {
	clean := t.TempDir()
	os.WriteFile(filepath.Join(clean, "main.go"), []byte("package main"), 0644)
	if err := CheckNoMixedLang(clean, "go", nil); err != nil {
		t.Errorf("unexpected error for single-language project: %v", err)
	}

	mixed := t.TempDir()
	os.WriteFile(filepath.Join(mixed, "main.go"), []byte("package main"), 0644)
	os.WriteFile(filepath.Join(mixed, "script.py"), []byte("print('x')"), 0644)
	err := CheckNoMixedLang(mixed, "go", nil)
	if err == nil || !strings.Contains(err.Error(), ".py") {
		t.Errorf("expected mixed-language error mentioning .py, got: %v", err)
	}

	bad := t.TempDir()
	sub := filepath.Join(bad, "sub")
	os.Mkdir(sub, 0000)
	defer os.Chmod(sub, 0755)
	if err := CheckNoMixedLang(bad, "go", nil); err == nil {
		t.Log("walk error path not triggered on this platform")
	}
}
