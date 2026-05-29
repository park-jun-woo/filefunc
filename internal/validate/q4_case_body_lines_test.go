//ff:func feature=validate type=util control=sequence
//ff:what test: TestQ4CaseBodyLines
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestQ4CaseBodyLines(t *testing.T) {
	src := `package p
func f(x int) {
	switch x {
	case 1:
		a := 1
		_ = a
	case 2:
	}
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "f.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var cases []*ast.CaseClause
	ast.Inspect(file, func(n ast.Node) bool {
		if cc, ok := n.(*ast.CaseClause); ok {
			cases = append(cases, cc)
		}
		return true
	})
	if len(cases) != 2 {
		t.Fatalf("expected 2 cases, got %d", len(cases))
	}

	// first case has 2 body stmts spanning from colon to last stmt
	if got := q4CaseBodyLines(fset, cases[0]); got != 2 {
		t.Errorf("case 1 body: got %d, want 2", got)
	}

	// second case empty → 0
	if got := q4CaseBodyLines(fset, cases[1]); got != 0 {
		t.Errorf("empty case body: got %d, want 0", got)
	}

	// synthetic case where the body's last stmt ends before the colon line
	// → negative span clamped to 0
	synFset := token.NewFileSet()
	synFile := synFset.AddFile("syn.go", synFset.Base(), 100)
	synFile.AddLine(10)
	synFile.AddLine(20)
	colonPos := synFile.Pos(25) // later line
	bodyPos := synFile.Pos(5)   // earlier line
	syn := &ast.CaseClause{
		Colon: colonPos,
		Body:  []ast.Stmt{&ast.EmptyStmt{Semicolon: bodyPos}},
	}
	if got := q4CaseBodyLines(synFset, syn); got != 0 {
		t.Errorf("negative span: got %d, want 0", got)
	}
}
