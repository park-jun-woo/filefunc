//ff:func feature=validate type=util control=iteration dimension=1
//ff:what test: TestCheckQ4Stmt
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckQ4Stmt(t *testing.T) {
	src := `package p
func f(kind string, v interface{}) {
	if kind == "x" {
		_ = 0
	}
	for i := 0; i < 3; i++ {
		_ = i
		_ = i + 1
		_ = i + 2
		_ = i + 3
		_ = i + 4
		_ = i + 5
		_ = i + 6
		_ = i + 7
		_ = i + 8
		_ = i + 9
		_ = i + 10
	}
	items := []int{1}
	for _, item := range items {
		_ = item
	}
	switch kind {
	case "a":
		_ = 1
	}
	switch v.(type) {
	case int:
		_ = 1
	}
	x := 0
	_ = x
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	var got []model.Violation
	for _, stmt := range fn.Body.List {
		got = checkQ4Stmt(fset, "f.go", "f", stmt, got)
	}
	// the for-loop body has 11 pure lines → one Q4 violation
	expectViolation(t, got, "Q4")

	// an assignment statement (default case of the switch) yields no violation
	noViolation := checkQ4Stmt(fset, "f.go", "f", fn.Body.List[len(fn.Body.List)-1], nil)
	expectNoViolation(t, noViolation)
}
