//ff:func feature=validate type=util control=sequence
//ff:what test: TestControlMatch
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestControlMatch(t *testing.T) {
	// no funcs (const-only) → (false, nil)
	expectNoViolation(t,
		ruleViolations(ControlMatch, mustParse(t, "testdata/const_only.go"), nil, backingA10))

	// declared control != backing.Control → (false, nil)
	expectNoViolation(t,
		ruleViolations(ControlMatch, mustParse(t, "testdata/no_control.go"), nil, backingA10))

	// MustHave switch but none present → A10 violation
	expectViolation(t,
		ruleViolations(ControlMatch, mustParse(t, "testdata/selection_no_switch.go"), nil, backingA10), "A10")

	// MustHave switch and present → (false, nil)
	expectNoViolation(t,
		ruleViolations(ControlMatch, mustParse(t, "testdata/selection_with_switch.go"), nil, backingA10))

	// MustNotHave loop present (sequence) → A12 violation
	expectViolation(t,
		ruleViolations(ControlMatch, mustParse(t, "testdata/sequence_with_loop.go"), nil, backingA12), "A12")

	// nil annotation → (false, nil)
	expectNoViolation(t,
		ruleViolations(ControlMatch, &model.GoFile{Path: "x.go", Funcs: []string{"f"}}, nil, backingA10))

	// control matches but no MustHave/MustNotHave constraint → (false, nil)
	noConstraint := &ControlMatchBacking{Control: "selection", Rule: "AX"}
	expectNoViolation(t,
		ruleViolations(ControlMatch, mustParse(t, "testdata/selection_no_switch.go"), nil, noConstraint))
}
