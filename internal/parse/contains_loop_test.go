//ff:func feature=parse type=util control=sequence
//ff:what test: TestContainsLoop
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestContainsLoop(t *testing.T) {
	bodyOf := func(src string) []ast.Stmt {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "test.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f.Decls[0].(*ast.FuncDecl).Body.List
	}

	if !containsLoop(bodyOf("package x\nfunc F() { for {} }\n")) {
		t.Errorf("for loop not detected")
	}
	if !containsLoop(bodyOf("package x\nfunc F() { for range []int{} {} }\n")) {
		t.Errorf("range loop not detected")
	}
	if containsLoop(bodyOf("package x\nfunc F() { if true {} }\n")) {
		t.Errorf("if should not count as loop")
	}
}
