//ff:func feature=validate type=util control=sequence
//ff:what test: TestAnnotationAtTopCSharp
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAnnotationAtTopCSharp(t *testing.T) {
	// annotation after using → A6 violation
	expectViolation(t,
		ruleViolations(AnnotationAtTopCSharp, &model.CSharpFile{Path: "testdata/cs_a6_bad.cs"}, nil, nil),
		"A6")

	// clean file → no violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopCSharp, &model.CSharpFile{Path: "testdata/cs_clean.cs"}, nil, nil))

	// non-existent file → os.Open fails, returns (false, nil)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopCSharp, &model.CSharpFile{Path: "testdata/does_not_exist.cs"}, nil, nil))

	// line longer than scanner buffer → scanner.Err, returns (false, err)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopCSharp, &model.CSharpFile{Path: "testdata/cs_long_line.cs"}, nil, nil))
}
