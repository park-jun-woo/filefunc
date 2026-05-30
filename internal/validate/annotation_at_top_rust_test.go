//ff:func feature=validate type=util control=sequence
//ff:what test: TestAnnotationAtTopRust
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAnnotationAtTopRust(t *testing.T) {
	// annotation after use → A6 violation
	expectViolation(t,
		ruleViolations(AnnotationAtTopRust, &model.RustFile{Path: "testdata/rs_a6_bad.rs"}, nil, nil),
		"A6")

	// clean file → no violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopRust, &model.RustFile{Path: "testdata/rs_clean.rs"}, nil, nil))

	// non-existent file → os.Open fails, returns (false, nil)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopRust, &model.RustFile{Path: "testdata/does_not_exist.rs"}, nil, nil))

	// line longer than scanner buffer → scanner.Err, returns (false, err)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopRust, &model.RustFile{Path: "testdata/rs_long_line.rs"}, nil, nil))
}
