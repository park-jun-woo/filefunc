//ff:func feature=validate type=util control=sequence
//ff:what test: TestCountMax
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCountMax(t *testing.T) {
	// two funcs exceed F1 max (1) → violation
	expectViolation(t,
		ruleViolations(CountMax, &model.GoFile{Path: "x.go", Funcs: []string{"a", "b"}}, nil, backingF1), "F1")

	// one func within F1 max → no violation
	expectNoViolation(t,
		ruleViolations(CountMax, &model.GoFile{Path: "x.go", Funcs: []string{"a"}}, nil, backingF1))

	// two types exceed F2 max (1) → violation
	expectViolation(t,
		ruleViolations(CountMax, &model.GoFile{Path: "x.go", Types: []string{"A", "B"}}, nil, backingF2), "F2")
}
