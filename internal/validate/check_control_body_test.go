//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckControlBody
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckControlBody(t *testing.T) {
	// long control body → Q4 violation
	expectViolation(t,
		ruleViolations(CheckControlBody, mustParse(t, "testdata/q4_range_long.go"), nil, nil), "Q4")

	// nested control within limit → no violation
	expectNoViolation(t,
		ruleViolations(CheckControlBody, mustParse(t, "testdata/q4_range_nested_ok.go"), nil, nil))

	// file with a non-func top-level decl → that decl is skipped, no violation
	expectNoViolation(t,
		ruleViolations(CheckControlBody, mustParse(t, "testdata/q4_with_vardecl.go"), nil, nil))

	// unparseable path → returns (false, nil)
	expectNoViolation(t,
		ruleViolations(CheckControlBody, &model.GoFile{Path: "testdata/does_not_exist.go"}, nil, nil))
}
