//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckDepthLimit
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckDepthLimit(t *testing.T) {
	// depth over default limit (2) → Q1 violation
	over := &model.GoFile{Path: "over.go", MaxDepth: 3}
	expectViolation(t, ruleViolations(CheckDepthLimit, over, nil, nil), "Q1")

	// depth within default limit → no violation
	ok := &model.GoFile{Path: "ok.go", MaxDepth: 2}
	expectNoViolation(t, ruleViolations(CheckDepthLimit, ok, nil, nil))

	// iteration dimension=2 raises limit to 3 → depth 3 is allowed
	iter := &model.GoFile{
		Path:     "iter.go",
		MaxDepth: 3,
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "iteration", "dimension": "2"},
		},
	}
	expectNoViolation(t, ruleViolations(CheckDepthLimit, iter, nil, nil))
}
