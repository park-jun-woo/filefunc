//ff:func feature=parse type=util control=sequence
//ff:what test: TestExtractFuncSourceCSharp
package parse

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractFuncSourceCSharp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "calc.cs")
	src := `public class C {
    public int Add(int a, int b) {
        return a + b;
    }
}`
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := ExtractFuncSourceCSharp(path)
	if err != nil {
		t.Fatalf("ExtractFuncSourceCSharp: %v", err)
	}
	if !strings.Contains(out, "public int Add(int a, int b)") {
		t.Errorf("missing signature in %q", out)
	}
	if !strings.Contains(out, "return a + b;") {
		t.Errorf("missing body in %q", out)
	}

	// no function: empty string
	empty := filepath.Join(dir, "Empty.cs")
	os.WriteFile(empty, []byte("public class Empty {}\n"), 0644)
	out, err = ExtractFuncSourceCSharp(empty)
	if err != nil {
		t.Fatalf("ExtractFuncSourceCSharp empty: %v", err)
	}
	if out != "" {
		t.Errorf("expected empty output, got %q", out)
	}

	// read error: nonexistent file
	if _, err := ExtractFuncSourceCSharp(filepath.Join(dir, "nope.cs")); err == nil {
		t.Error("expected error for nonexistent file")
	}
}
