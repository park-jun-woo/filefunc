//ff:func feature=parse type=util control=sequence
//ff:what test: TestCollectTypeRefs
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCollectTypeRefs(t *testing.T) {
	src := `package x

func Foo() {
	var a mdl.Thing
	var b Local
	var c other.External
	_, _, _ = a, b, c
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	fd := f.Decls[0].(*ast.FuncDecl)
	imports := map[string]string{"mdl": "model"}
	types := map[string]bool{"Local": true}
	seen := make(map[string]bool)
	CollectTypeRefs(fd, imports, types, seen)

	if !seen["Thing"] {
		t.Errorf("missing Thing (project import selector) in %v", seen)
	}
	if !seen["Local"] {
		t.Errorf("missing Local (project type ident) in %v", seen)
	}
	if seen["External"] {
		t.Errorf("External should not be collected (unknown import) in %v", seen)
	}
}
