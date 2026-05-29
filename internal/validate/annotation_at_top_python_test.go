//ff:func feature=validate type=util control=sequence
//ff:what test: TestAnnotationAtTopPython
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestAnnotationAtTopPython(t *testing.T) {
	// annotation after import → A6 violation
	expectViolation(t,
		ruleViolations(AnnotationAtTopPython, mustParsePython(t, "testdata/py_annotation_after_import.py"), nil, nil),
		"A6")

	// clean file → no violation
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopPython, mustParsePython(t, "testdata/py_clean.py"), nil, nil))

	// non-existent file → os.Open fails, returns (false, nil)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopPython, &model.PythonFile{Path: "testdata/does_not_exist.py"}, nil, nil))

	// line longer than scanner buffer → scanner.Err, returns (false, err)
	expectNoViolation(t,
		ruleViolations(AnnotationAtTopPython, &model.PythonFile{Path: "testdata/py_long_line.py"}, nil, nil))
}
