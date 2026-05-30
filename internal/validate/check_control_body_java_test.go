//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckControlBodyJava
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckControlBodyJava(t *testing.T) {
	// PURE lines over 10 → Q4 violation
	over := &model.JavaFile{
		Path: "over.java",
		Q4Violations: []model.Q4Result{
			{FuncName: "f", StmtType: "for", PureLines: 11, Line: 3},
		},
	}
	expectViolation(t, ruleViolations(CheckControlBodyJava, over, nil, nil), "Q4")

	// PURE lines within limit → no violation
	ok := &model.JavaFile{
		Path: "ok.java",
		Q4Violations: []model.Q4Result{
			{FuncName: "g", StmtType: "for", PureLines: 10, Line: 3},
		},
	}
	expectNoViolation(t, ruleViolations(CheckControlBodyJava, ok, nil, nil))

	// non-Java file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckControlBodyJava, &model.GoFile{Path: "x.go"}, nil, nil))
}
