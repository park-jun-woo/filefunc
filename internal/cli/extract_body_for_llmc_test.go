//ff:func feature=cli type=util control=sequence
//ff:what test: TestExtractBodyForLlmc
package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestExtractBodyForLlmc(t *testing.T) {
	tmp := t.TempDir()

	// default (go): real file with a func → returns body text
	goFile := filepath.Join(tmp, "x.go")
	os.WriteFile(goFile, []byte("package main\n\nfunc x() { y := 1; _ = y }\n"), 0644)
	if body := ExtractBodyForLlmc(&model.GoFile{Path: goFile}); body == "" {
		t.Errorf("go: expected non-empty body")
	}

	// default (go): unreadable path → ""
	if body := ExtractBodyForLlmc(&model.GoFile{Path: filepath.Join(tmp, "missing.go")}); body != "" {
		t.Errorf("go missing: got %q, want empty", body)
	}

	// python branch: missing path → error path returns ""
	pyMissing := langStub{GoFile: &model.GoFile{Path: filepath.Join(tmp, "missing.py")}, lang: "python"}
	if body := ExtractBodyForLlmc(pyMissing); body != "" {
		t.Errorf("python missing: got %q, want empty", body)
	}

	// python branch: valid file → returns extracted body
	pyFile := filepath.Join(tmp, "x.py")
	os.WriteFile(pyFile, []byte("def foo():\n    return 1\n"), 0644)
	pyStub := langStub{GoFile: &model.GoFile{Path: pyFile}, lang: "python"}
	if body := ExtractBodyForLlmc(pyStub); body == "" {
		t.Errorf("python valid: expected non-empty body")
	}

	// typescript branch: missing path → error path returns ""
	tsMissing := langStub{GoFile: &model.GoFile{Path: filepath.Join(tmp, "missing.ts")}, lang: "typescript"}
	if body := ExtractBodyForLlmc(tsMissing); body != "" {
		t.Errorf("typescript missing: got %q, want empty", body)
	}

	// typescript branch: valid file → returns extracted body
	tsFile := filepath.Join(tmp, "x.ts")
	os.WriteFile(tsFile, []byte("function foo() {\n  return 1;\n}\n"), 0644)
	tsStub := langStub{GoFile: &model.GoFile{Path: tsFile}, lang: "typescript"}
	if body := ExtractBodyForLlmc(tsStub); body == "" {
		t.Errorf("typescript valid: expected non-empty body")
	}
}
