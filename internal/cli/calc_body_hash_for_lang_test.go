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

	h, err = CalcBodyHashForLang(&model.CSharpFile{BodyHash: "cshash"})
	if err != nil || h != "cshash" {
		t.Errorf("csharp = (%q, %v), want cshash", h, err)
	}

	h, err = CalcBodyHashForLang(&model.JavaFile{BodyHash: "javahash"})
	if err != nil || h != "javahash" {
		t.Errorf("java = (%q, %v), want javahash", h, err)
	}

	h, err = CalcBodyHashForLang(&model.RustFile{BodyHash: "rusthash"})
	if err != nil || h != "rusthash" {
		t.Errorf("rust = (%q, %v), want rusthash", h, err)
	}

	if h, err := CalcBodyHashForLang(langStub{lang: "python"}); err != nil || h != "" {
		t.Errorf("python !ok = (%q, %v), want empty", h, err)
	}
	if h, err := CalcBodyHashForLang(langStub{lang: "typescript"}); err != nil || h != "" {
		t.Errorf("typescript !ok = (%q, %v), want empty", h, err)
	}
	if h, err := CalcBodyHashForLang(langStub{lang: "csharp"}); err != nil || h != "" {
		t.Errorf("csharp !ok = (%q, %v), want empty", h, err)
	}
	if h, err := CalcBodyHashForLang(langStub{lang: "java"}); err != nil || h != "" {
		t.Errorf("java !ok = (%q, %v), want empty", h, err)
	}
	if h, err := CalcBodyHashForLang(langStub{lang: "rust"}); err != nil || h != "" {
		t.Errorf("rust !ok = (%q, %v), want empty", h, err)
	}

	tmp := t.TempDir()
	goFile := filepath.Join(tmp, "x.go")
	os.WriteFile(goFile, []byte("package main\n\nfunc x() {}\n"), 0644)
	if _, err := CalcBodyHashForLang(&model.GoFile{Path: goFile}); err != nil {
		t.Errorf("go dispatch error: %v", err)
	}
}
