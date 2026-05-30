//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckControlBodyRust
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckControlBodyRust(t *testing.T) {
	// PURE lines over 10 → Q4 violation
	over := &model.RustFile{
		Path: "over.rs",
		Q4Violations: []model.Q4Result{
			{FuncName: "f", StmtType: "for", PureLines: 11, Line: 3},
		},
	}
	expectViolation(t, ruleViolations(CheckControlBodyRust, over, nil, nil), "Q4")

	// PURE lines within limit → no violation
	ok := &model.RustFile{
		Path: "ok.rs",
		Q4Violations: []model.Q4Result{
			{FuncName: "g", StmtType: "for", PureLines: 10, Line: 3},
		},
	}
	expectNoViolation(t, ruleViolations(CheckControlBodyRust, ok, nil, nil))

	// non-Rust file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckControlBodyRust, &model.GoFile{Path: "x.go"}, nil, nil))
}
