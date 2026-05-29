//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckQ4Block
package validate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckQ4Block(t *testing.T) {
	firstRangeBody := func(path string) (*token.FileSet, *ast.BlockStmt) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		var body *ast.BlockStmt
		ast.Inspect(f, func(n ast.Node) bool {
			if rs, ok := n.(*ast.RangeStmt); ok && body == nil {
				body = rs.Body
				return false
			}
			return true
		})
		if body == nil {
			t.Fatalf("no range stmt in %s", path)
		}
		return fset, body
	}

	// long range body → Q4 violation
	fset, body := firstRangeBody("testdata/q4_range_long.go")
	got := checkQ4Block(fset, "q4_range_long.go", "Q4RangeLong", "range", body, nil)
	if len(got) == 0 || got[0].Rule != "Q4" {
		t.Errorf("long body: expected Q4, got %v", got)
	}

	// short/nested-ok range body → no violation
	fset2, body2 := firstRangeBody("testdata/q4_range_nested_ok.go")
	if got := checkQ4Block(fset2, "ok.go", "OK", "range", body2, nil); len(got) != 0 {
		t.Errorf("ok body: expected no violation, got %v", got)
	}

	// nil body → returns input unchanged
	in := []model.Violation{{Rule: "X"}}
	if got := checkQ4Block(fset, "x.go", "F", "range", nil, in); len(got) != 1 || got[0].Rule != "X" {
		t.Errorf("nil body: expected passthrough, got %v", got)
	}
}
