//ff:func feature=validate type=util control=sequence
//ff:what test: TestQ4BlockBodyLines
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestQ4BlockBodyLines(t *testing.T) {
	src := `package p
func f() {
	a := 1
	b := 2
	_ = a
	_ = b
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fn := file.Decls[0].(*ast.FuncDecl)

	// body has 4 inner lines between braces
	if got := q4BlockBodyLines(fset, fn.Body); got != 4 {
		t.Errorf("body lines: got %d, want 4", got)
	}

	// empty block on a single line → 0 (negative clamped)
	emptySrc := "package p\nfunc g() {}\n"
	fset2 := token.NewFileSet()
	file2, err := parser.ParseFile(fset2, "g.go", emptySrc, 0)
	if err != nil {
		t.Fatalf("parse empty: %v", err)
	}
	g := file2.Decls[0].(*ast.FuncDecl)
	if got := q4BlockBodyLines(fset2, g.Body); got != 0 {
		t.Errorf("empty body: got %d, want 0", got)
	}
}
