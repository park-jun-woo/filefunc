//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSourceJava
package parse

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractFuncSourceJava(t *testing.T) {
	dir := t.TempDir()

	// happy path: a method is extracted with signature + body
	path := filepath.Join(dir, "Calc.java")
	src := "class Calc {\n    int add(int a, int b) {\n        return a + b;\n    }\n}\n"
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := ExtractFuncSourceJava(path)
	if err != nil {
		t.Fatalf("ExtractFuncSourceJava: %v", err)
	}
	if !strings.Contains(out, "int add(int a, int b)") {
		t.Errorf("missing signature in %q", out)
	}

	// no function: empty string
	empty := filepath.Join(dir, "Empty.java")
	os.WriteFile(empty, []byte("class Empty {}\n"), 0644)
	out, err = ExtractFuncSourceJava(empty)
	if err != nil {
		t.Fatalf("ExtractFuncSourceJava empty: %v", err)
	}
	if out != "" {
		t.Errorf("expected empty output, got %q", out)
	}

	// read error: nonexistent file
	if _, err := ExtractFuncSourceJava(filepath.Join(dir, "nope.java")); err == nil {
		t.Error("expected error for nonexistent file")
	}

	// two methods: only the first (by source order) is extracted
	multi := filepath.Join(dir, "Multi.java")
	msrc := "class Multi {\n    int first() { return 1; }\n    int second() { return 2; }\n}\n"
	os.WriteFile(multi, []byte(msrc), 0644)
	out, err = ExtractFuncSourceJava(multi)
	if err != nil {
		t.Fatalf("ExtractFuncSourceJava multi: %v", err)
	}
	if !strings.Contains(out, "first") || strings.Contains(out, "second") {
		t.Errorf("expected only first method, got %q", out)
	}
}
