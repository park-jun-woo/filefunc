//ff:func feature=parse type=util control=sequence
//ff:what test: TestCollectVarNames
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCollectVarNames(t *testing.T) {
	src := `package x

var A, B, C = 1, 2, 3
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	gd := f.Decls[0].(*ast.GenDecl)
	vs := gd.Specs[0].(*ast.ValueSpec)
	names := CollectVarNames(vs)
	if len(names) != 3 || names[0] != "A" || names[1] != "B" || names[2] != "C" {
		t.Errorf("CollectVarNames = %v, want [A B C]", names)
	}
}
