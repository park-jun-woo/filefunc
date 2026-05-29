//ff:func feature=parse type=util control=sequence
//ff:what test: TestBuildImportMap
package parse

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestBuildImportMap(t *testing.T) {
	src := `package x
import (
	"fmt"
	"github.com/me/proj/internal/foo"
	bar "github.com/me/proj/internal/baz"
	"github.com/other/lib/qux"
)
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	m := BuildImportMap(f, "github.com/me/proj")
	if len(m) != 2 {
		t.Fatalf("len = %d, want 2 (got %v)", len(m), m)
	}
	if m["foo"] != "foo" {
		t.Errorf("m[foo] = %q, want %q", m["foo"], "foo")
	}
	if m["bar"] != "baz" {
		t.Errorf("m[bar] = %q, want %q", m["bar"], "baz")
	}
	if _, ok := m["fmt"]; ok {
		t.Errorf("fmt should be excluded (external)")
	}
	if _, ok := m["qux"]; ok {
		t.Errorf("qux should be excluded (external module)")
	}
}
