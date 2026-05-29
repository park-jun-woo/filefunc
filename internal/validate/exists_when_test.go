//ff:func feature=validate type=util control=sequence
//ff:what test: TestExistsWhen
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestExistsWhen(t *testing.T) {
	backing := &ExistsWhenBacking{When: "HasFuncs", Need: "ff:func", Rule: "A1", Level: "ERROR", Message: "missing"}

	// precondition not met (no funcs) → no violation
	noFunc := &model.GoFile{Path: "no_func.go"}
	expectNoViolation(t, ruleViolations(ExistsWhen, noFunc, nil, backing))

	// precondition met and need present → no violation
	withAnn := &model.GoFile{Path: "with.go", Funcs: []string{"f"},
		Annotation: &model.Annotation{Func: map[string]string{"feature": "validate"}}}
	expectNoViolation(t, ruleViolations(ExistsWhen, withAnn, nil, backing))

	// precondition met but need missing → violation
	missing := &model.GoFile{Path: "missing.go", Funcs: []string{"f"}}
	expectViolation(t, ruleViolations(ExistsWhen, missing, nil, backing), "A1")
}
