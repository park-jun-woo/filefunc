//ff:func feature=validate type=util control=sequence
//ff:what test: TestAnnotationAtTopJava
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAnnotationAtTopJava(t *testing.T) {
	// annotation after import → A6 violation
	expectViolation(t,
		ruleViolations(AnnotationAtTopJava, &model.JavaFile{Path: "testdata/java_a6_bad.java"}, nil, nil),
		"A6")

	// clean file → no violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopJava, &model.JavaFile{Path: "testdata/java_clean.java"}, nil, nil))

	// non-existent file → os.Open fails, returns (false, nil)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopJava, &model.JavaFile{Path: "testdata/does_not_exist.java"}, nil, nil))

	// line longer than scanner buffer → scanner.Err, returns (false, err)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopJava, &model.JavaFile{Path: "testdata/java_long_line.java"}, nil, nil))
}
