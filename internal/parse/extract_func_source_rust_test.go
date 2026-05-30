//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSourceRust
package parse

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractFuncSourceRust(t *testing.T) {
	dir := t.TempDir()

	// happy path: a function_item is extracted with signature + body
	path := filepath.Join(dir, "lib.rs")
	src := "fn add(a: i32, b: i32) -> i32 {\n    a + b\n}\n"
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := ExtractFuncSourceRust(path)
	if err != nil {
		t.Fatalf("ExtractFuncSourceRust: %v", err)
	}
	if !strings.Contains(out, "fn add(a: i32, b: i32)") {
		t.Errorf("missing signature in %q", out)
	}

	// no function: empty string
	empty := filepath.Join(dir, "empty.rs")
	os.WriteFile(empty, []byte("const X: i32 = 1;\n"), 0644)
	out, err = ExtractFuncSourceRust(empty)
	if err != nil {
		t.Fatalf("ExtractFuncSourceRust empty: %v", err)
	}
	if out != "" {
		t.Errorf("expected empty output, got %q", out)
	}

	// read error: nonexistent file
	if _, err := ExtractFuncSourceRust(filepath.Join(dir, "nope.rs")); err == nil {
		t.Error("expected error for nonexistent file")
	}

	// method inside an impl block is still the first function_item extracted
	method := filepath.Join(dir, "method.rs")
	os.WriteFile(method, []byte("impl S {\n    fn go(&self) -> i32 {\n        1\n    }\n}\n"), 0644)
	out, err = ExtractFuncSourceRust(method)
	if err != nil {
		t.Fatalf("ExtractFuncSourceRust method: %v", err)
	}
	if !strings.Contains(out, "fn go(&self)") {
		t.Errorf("missing impl method signature in %q", out)
	}
}
