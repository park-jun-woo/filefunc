//ff:func feature=validate type=util control=sequence
//ff:what test: TestAnnotationAtTop
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAnnotationAtTop(t *testing.T) {
	// annotation after func declaration → A6 violation
	expectViolation(t,
		ruleViolations(AnnotationAtTop, mustParse(t, "testdata/annotation_after_func.go"), nil, nil),
		"A6")

	// clean file → no violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTop, mustParse(t, "testdata/clean.go"), nil, nil))

	// non-existent file → os.Open fails, returns (false, nil)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTop, &model.GoFile{Path: "testdata/does_not_exist.go"}, nil, nil))

	// clean file again to exercise the var/type seenCode branches without violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTop, mustParse(t, "testdata/clean.go"), nil, nil))

	// a line longer than bufio.Scanner's 64KB buffer makes scanner.Err return
	// bufio.ErrTooLong; AnnotationAtTop returns (false, err) → no violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTop, &model.GoFile{Path: "testdata/huge_line.go"}, nil, nil))
}
