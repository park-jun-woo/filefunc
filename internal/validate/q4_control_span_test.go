//ff:func feature=validate type=util control=sequence
//ff:what test: TestQ4ControlSpan
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestQ4ControlSpan(t *testing.T) {
	src := `package p
func f(xs []int) {
	for _, x := range xs {
		_ = x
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
	stmts := fn.Body.List

	// first stmt is a range loop spanning 3 lines
	if got := q4ControlSpan(fset, stmts[0]); got != 3 {
		t.Errorf("range span: got %d, want 3", got)
	}

	// second stmt is an assignment (not control) → 0
	if got := q4ControlSpan(fset, stmts[1]); got != 0 {
		t.Errorf("assign span: got %d, want 0", got)
	}
}
