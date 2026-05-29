//ff:func feature=validate type=util control=sequence
//ff:what test: TestValidDimension
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestValidDimension(t *testing.T) {
	// dimension=0 → A16 violation
	expectViolation(t,
		ruleViolations(ValidDimension, mustParse(t, "testdata/bad_dimension_value.go"), nil, nil),
		"A16")

	// dimension=2 → no violation
	expectNoViolation(t,
		ruleViolations(ValidDimension, mustParse(t, "testdata/dimension2_depth3.go"), nil, nil))

	// has annotation but no dimension= → no violation (line 20 branch)
	expectNoViolation(t,
		ruleViolations(ValidDimension, mustParse(t, "testdata/clean.go"), nil, nil))

	// no funcs / no annotation → no violation
	expectNoViolation(t,
		ruleViolations(ValidDimension, &model.GoFile{Path: "testdata/clean.go"}, nil, nil))
}
