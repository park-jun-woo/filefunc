//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckQ4Cases
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckQ4Cases(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "testdata/q4_case_long.go", nil, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var switchBody, funcBody *ast.BlockStmt
	ast.Inspect(f, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.SwitchStmt:
			if switchBody == nil {
				switchBody = s.Body
			}
		case *ast.FuncDecl:
			funcBody = s.Body
		}
		return true
	})

	// switch with a long case → Q4 violation
	got := checkQ4Cases(fset, "q4_case_long.go", "Q4CaseLong", switchBody, nil)
	if len(got) == 0 || got[0].Rule != "Q4" {
		t.Errorf("long case: expected Q4, got %v", got)
	}

	// a block whose statements are not case clauses → all skipped, no violation
	if got := checkQ4Cases(fset, "fn.go", "Fn", funcBody, nil); len(got) != 0 {
		t.Errorf("non-case block: expected no violation, got %v", got)
	}

	// nil body → returns input unchanged
	in := []model.Violation{{Rule: "X"}}
	if got := checkQ4Cases(fset, "x.go", "F", nil, in); len(got) != 1 || got[0].Rule != "X" {
		t.Errorf("nil body: expected passthrough, got %v", got)
	}
}
