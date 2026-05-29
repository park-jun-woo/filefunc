//ff:func feature=validate type=util control=sequence
//ff:what test: TestAnnotationAtTopTypeScript
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAnnotationAtTopTypeScript(t *testing.T) {
	// annotation after import → A6 violation
	expectViolation(t,
		ruleViolations(AnnotationAtTopTypeScript, &model.TypeScriptFile{Path: "testdata/ts_a6_bad.ts"}, nil, nil),
		"A6")

	// clean file → no violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopTypeScript, &model.TypeScriptFile{Path: "testdata/ts_clean.ts"}, nil, nil))

	// non-existent file → os.Open fails, returns (false, nil)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopTypeScript, &model.TypeScriptFile{Path: "testdata/does_not_exist.ts"}, nil, nil))

	// line longer than scanner buffer → scanner.Err, returns (false, err)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopTypeScript, &model.TypeScriptFile{Path: "testdata/ts_long_line.ts"}, nil, nil))
}
