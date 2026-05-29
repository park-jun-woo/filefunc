//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckFuncLinesPython
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckFuncLinesPython(t *testing.T) {
	// func over 1000 lines → Q2 violation
	q2 := &model.PythonFile{Path: "q2.py", FuncLines: map[string]int{"big": 1001}}
	expectViolation(t, ruleViolations(CheckFuncLinesPython, q2, nil, nil), "Q2")

	// sequence func over 100 lines → Q3 violation
	q3 := &model.PythonFile{
		Path:      "q3.py",
		FuncLines: map[string]int{"mid": 101},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectViolation(t, ruleViolations(CheckFuncLinesPython, q3, nil, nil), "Q3")

	// short func → no violation
	ok := &model.PythonFile{
		Path:      "ok.py",
		FuncLines: map[string]int{"small": 10},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectNoViolation(t, ruleViolations(CheckFuncLinesPython, ok, nil, nil))

	// non-Python file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckFuncLinesPython, &model.GoFile{Path: "x.go"}, nil, nil))
}
