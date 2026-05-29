//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckFuncLines
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckFuncLines(t *testing.T) {
	// func over 1000 lines → Q2 violation
	expectViolation(t,
		ruleViolations(CheckFuncLines, mustParse(t, "testdata/long_func.go"), nil, nil), "Q2")

	// sequence func over 100 lines → Q3 violation
	expectViolation(t,
		ruleViolations(CheckFuncLines, mustParse(t, "testdata/medium_func.go"), nil, nil), "Q3")

	// short clean file → no violation
	expectNoViolation(t,
		ruleViolations(CheckFuncLines, mustParse(t, "testdata/selection_no_switch.go"), nil, nil))

	// file with a non-func top-level decl → that decl is skipped, no violation
	expectNoViolation(t,
		ruleViolations(CheckFuncLines, mustParse(t, "testdata/q4_with_vardecl.go"), nil, nil))

	// unparseable path → returns (false, nil)
	expectNoViolation(t,
		ruleViolations(CheckFuncLines, &model.GoFile{Path: "testdata/does_not_exist.go"}, nil, nil))
}
