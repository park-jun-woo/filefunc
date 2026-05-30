//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckControlBodyCSharp
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckControlBodyCSharp(t *testing.T) {
	// PURE lines over 10 → Q4 violation
	over := &model.CSharpFile{
		Path: "over.cs",
		Q4Violations: []model.Q4Result{
			{FuncName: "f", StmtType: "for", PureLines: 11, Line: 3},
		},
	}
	expectViolation(t, ruleViolations(CheckControlBodyCSharp, over, nil, nil), "Q4")

	// PURE lines within limit → no violation
	ok := &model.CSharpFile{
		Path: "ok.cs",
		Q4Violations: []model.Q4Result{
			{FuncName: "g", StmtType: "for", PureLines: 10, Line: 3},
		},
	}
	expectNoViolation(t, ruleViolations(CheckControlBodyCSharp, ok, nil, nil))

	// non-C# file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckControlBodyCSharp, &model.GoFile{Path: "x.go"}, nil, nil))
}
