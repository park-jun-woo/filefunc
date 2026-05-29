//ff:func feature=cli type=util control=sequence
//ff:what test: TestCalcBodyHashForLang
package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCalcBodyHashForLang(t *testing.T) {
	h, err := CalcBodyHashForLang(&model.PythonFile{BodyHash: "pyhash"})
	if err != nil || h != "pyhash" {
		t.Errorf("python = (%q, %v), want pyhash", h, err)
	}

	h, err = CalcBodyHashForLang(&model.TypeScriptFile{BodyHash: "tshash"})
	if err != nil || h != "tshash" {
		t.Errorf("typescript = (%q, %v), want tshash", h, err)
	}

	if h, err := CalcBodyHashForLang(langStub{lang: "python"}); err != nil || h != "" {
		t.Errorf("python !ok = (%q, %v), want empty", h, err)
	}
	if h, err := CalcBodyHashForLang(langStub{lang: "typescript"}); err != nil || h != "" {
		t.Errorf("typescript !ok = (%q, %v), want empty", h, err)
	}

	tmp := t.TempDir()
	goFile := filepath.Join(tmp, "x.go")
	os.WriteFile(goFile, []byte("package main\n\nfunc x() {}\n"), 0644)
	if _, err := CalcBodyHashForLang(&model.GoFile{Path: goFile}); err != nil {
		t.Errorf("go dispatch error: %v", err)
	}
}
