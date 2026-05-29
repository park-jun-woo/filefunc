//ff:func feature=validate type=util control=sequence
//ff:what test: TestQ4InnerControlLines
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestQ4InnerControlLines(t *testing.T) {
	src := `package p
func f(xs []int) {
	for _, x := range xs {
		_ = x
	}
	if len(xs) > 0 {
		_ = xs
	}
	a := 1
	_ = a
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fn := file.Decls[0].(*ast.FuncDecl)

	// range loop (3 lines) + if (3 lines) = 6, assignments contribute 0
	if got := q4InnerControlLines(fset, fn.Body.List); got != 6 {
		t.Errorf("inner control lines: got %d, want 6", got)
	}

	// empty stmt list → 0
	if got := q4InnerControlLines(fset, nil); got != 0 {
		t.Errorf("empty: got %d, want 0", got)
	}
}
