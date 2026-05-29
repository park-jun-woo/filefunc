//ff:func feature=parse type=util control=sequence
//ff:what test: TestFirstFuncBodyStmts
package parse

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestFirstFuncBodyStmts(t *testing.T) {
	src := "package x\n\nvar Y = 1\n\nfunc init() { _ = 1 }\n\nfunc Foo() {\n\t_ = 1\n\t_ = 2\n}\n"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if stmts := firstFuncBodyStmts(f); len(stmts) != 2 {
		t.Errorf("firstFuncBodyStmts = %d stmts, want 2", len(stmts))
	}

	noFunc, err := parser.ParseFile(fset, "y.go", "package x\n\nvar Y = 1\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	if stmts := firstFuncBodyStmts(noFunc); stmts != nil {
		t.Errorf("firstFuncBodyStmts(no func) = %v, want nil", stmts)
	}
}
