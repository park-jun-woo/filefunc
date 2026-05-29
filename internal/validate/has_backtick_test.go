//ff:func feature=validate type=util control=sequence
//ff:what test: TestHasBacktick
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestHasBacktick(t *testing.T) {
	firstFunc := func(src string) *ast.FuncDecl {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "x.go", src, 0)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				return fd
			}
		}
		t.Fatal("no func")
		return nil
	}

	withBacktick := firstFunc("package p\nfunc f() string { return `raw` }\n")
	if !HasBacktick(withBacktick) {
		t.Errorf("expected backtick detected")
	}

	noBacktick := firstFunc("package p\nfunc f() string { return \"plain\" }\n")
	if HasBacktick(noBacktick) {
		t.Errorf("expected no backtick")
	}
}
