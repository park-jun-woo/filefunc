//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestDetectFromBody
package parse

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestDetectFromBody(t *testing.T) {
	cases := map[string]string{
		"func f() { switch {} }":                       "selection",
		"func f(x interface{}) { switch x.(type) {} }": "selection",
		"func f() { for {} }":                          "iteration",
		"func f() { for range []int{} {} }":            "iteration",
		"func f() { _ = 1 }":                           "sequence",
	}
	for snippet, want := range cases {
		src := "package x\n" + snippet
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "x.go", src, 0)
		if err != nil {
			t.Fatalf("parse %q: %v", snippet, err)
		}
		fd := f.Decls[0].(*ast.FuncDecl)
		if got := detectFromBody(fd.Body.List); got != want {
			t.Errorf("detectFromBody(%q) = %q, want %q", snippet, got, want)
		}
	}
}
