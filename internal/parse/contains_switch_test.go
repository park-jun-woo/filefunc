//ff:func feature=parse type=util control=sequence
//ff:what test: TestContainsSwitch
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestContainsSwitch(t *testing.T) {
	bodyOf := func(src string) []ast.Stmt {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "test.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		return f.Decls[0].(*ast.FuncDecl).Body.List
	}

	if !containsSwitch(bodyOf("package x\nfunc F(v int) { switch v {} }\n")) {
		t.Errorf("switch not detected")
	}
	if !containsSwitch(bodyOf("package x\nfunc F(v any) { switch v.(type) {} }\n")) {
		t.Errorf("type switch not detected")
	}
	if containsSwitch(bodyOf("package x\nfunc F() { if true {} }\n")) {
		t.Errorf("if should not count as switch")
	}
}
