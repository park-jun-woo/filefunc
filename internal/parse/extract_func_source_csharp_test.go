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
}
