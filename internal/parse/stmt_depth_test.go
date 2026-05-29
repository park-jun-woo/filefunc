//ff:func feature=parse type=util control=sequence
//ff:what test: TestStmtDepth
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestStmtDepth(t *testing.T) {
	src := `package p
func f() {
	for {
		if true {
			_ = 1
		}
	}
}`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	got := StmtDepth(fn.Body.List, 0)
	if got != 2 {
		t.Errorf("StmtDepth = %d, want 2", got)
	}
	if StmtDepth(nil, 3) != 3 {
		t.Errorf("StmtDepth(nil,3) = %d, want 3", StmtDepth(nil, 3))
	}
}
