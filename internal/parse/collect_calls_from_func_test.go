//ff:func feature=parse type=util control=sequence
//ff:what test: TestCollectCallsFromFunc
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCollectCallsFromFunc(t *testing.T) {
	src := `package x

func Caller() {
	Local()
	mdl.Build()
	println("not a project call")
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	fd := f.Decls[0].(*ast.FuncDecl)
	imports := map[string]string{"mdl": "model"}
	projFuncs := map[string]string{"Local": "mypkg"}
	seen := make(map[string]bool)
	collectCallsFromFunc(fd, imports, projFuncs, "mypkg", seen)

	if !seen["mypkg.Local"] {
		t.Errorf("missing mypkg.Local in %v", seen)
	}
	if !seen["model.Build"] {
		t.Errorf("missing model.Build in %v", seen)
	}
	if len(seen) != 2 {
		t.Errorf("seen = %v, want exactly 2 project calls", seen)
	}
}
