//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestCallName
package parse

import (
	"go/ast"
	"go/parser"
	"testing"
)

func TestCallName(t *testing.T) {
	imports := map[string]string{"mdl": "model"}
	funcs := map[string]string{"Local": "mypkg"}

	cases := []struct {
		expr string
		want string
	}{
		{"mdl.Build()", "model.Build"},      // project import selector
		{"other.Build()", ""},               // unknown import selector
		{"x.y.Z()", ""},                     // selector X not ident
		{"Local()", "mypkg.Local"},          // same-package func
		{"Unknown()", ""},                   // ident not in projFuncs
		{"f()()", ""},                       // Fun is neither ident nor selector
	}
	for _, c := range cases {
		e, err := parser.ParseExpr(c.expr)
		if err != nil {
			t.Fatalf("parse %q: %v", c.expr, err)
		}
		call, ok := e.(*ast.CallExpr)
		if !ok {
			t.Fatalf("%q is not a call expr", c.expr)
		}
		got := CallName(call, imports, funcs, "mypkg")
		if got != c.want {
			t.Errorf("CallName(%q) = %q, want %q", c.expr, got, c.want)
		}
	}
}
