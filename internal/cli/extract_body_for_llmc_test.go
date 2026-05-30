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

	// csharp branch: missing path → "", valid file → non-empty body
	csMissing := langStub{GoFile: &model.GoFile{Path: filepath.Join(tmp, "missing.cs")}, lang: "csharp"}
	if body := ExtractBodyForLlmc(csMissing); body != "" {
		t.Errorf("csharp missing: got %q, want empty", body)
	}
	csFile := filepath.Join(tmp, "x.cs")
	os.WriteFile(csFile, []byte("public class C {\n  public int Add() {\n    return 1;\n  }\n}\n"), 0644)
	csStub := langStub{GoFile: &model.GoFile{Path: csFile}, lang: "csharp"}
	if body := ExtractBodyForLlmc(csStub); body == "" {
		t.Errorf("csharp valid: expected non-empty body")
	}

	// java branch: missing path → "", valid file → non-empty body
	javaMissing := langStub{GoFile: &model.GoFile{Path: filepath.Join(tmp, "Missing.java")}, lang: "java"}
	if body := ExtractBodyForLlmc(javaMissing); body != "" {
		t.Errorf("java missing: got %q, want empty", body)
	}
	javaFile := filepath.Join(tmp, "X.java")
	os.WriteFile(javaFile, []byte("class X {\n  int add() {\n    return 1;\n  }\n}\n"), 0644)
	javaStub := langStub{GoFile: &model.GoFile{Path: javaFile}, lang: "java"}
	if body := ExtractBodyForLlmc(javaStub); body == "" {
		t.Errorf("java valid: expected non-empty body")
	}

	// rust branch: missing path → "", valid file → non-empty body
	rustMissing := langStub{GoFile: &model.GoFile{Path: filepath.Join(tmp, "missing.rs")}, lang: "rust"}
	if body := ExtractBodyForLlmc(rustMissing); body != "" {
		t.Errorf("rust missing: got %q, want empty", body)
	}
	rustFile := filepath.Join(tmp, "x.rs")
	os.WriteFile(rustFile, []byte("fn add() -> i32 {\n    1\n}\n"), 0644)
	rustStub := langStub{GoFile: &model.GoFile{Path: rustFile}, lang: "rust"}
	if body := ExtractBodyForLlmc(rustStub); body == "" {
		t.Errorf("rust valid: expected non-empty body")
	}
}
