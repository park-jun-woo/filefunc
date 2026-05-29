//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckControlBodyPython
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckControlBodyPython(t *testing.T) {
	// PURE lines over 10 → Q4 violation
	over := &model.PythonFile{
		Path: "over.py",
		Q4Violations: []model.Q4Result{
			{FuncName: "f", StmtType: "for", PureLines: 11, Line: 3},
		},
	}
	expectViolation(t, ruleViolations(CheckControlBodyPython, over, nil, nil), "Q4")

	// PURE lines within limit → no violation
	ok := &model.PythonFile{
		Path: "ok.py",
		Q4Violations: []model.Q4Result{
			{FuncName: "g", StmtType: "for", PureLines: 10, Line: 3},
		},
	}
	expectNoViolation(t, ruleViolations(CheckControlBodyPython, ok, nil, nil))

	// non-Python file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckControlBodyPython, &model.GoFile{Path: "x.go"}, nil, nil))
}
