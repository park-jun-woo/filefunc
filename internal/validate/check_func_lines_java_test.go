//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckFuncLinesJava
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckFuncLinesJava(t *testing.T) {
	// func over 1000 lines → Q2 violation
	q2 := &model.JavaFile{Path: "q2.java", FuncLines: map[string]int{"big": 1001}}
	expectViolation(t, ruleViolations(CheckFuncLinesJava, q2, nil, nil), "Q2")

	// sequence func over 100 lines → Q3 violation
	q3 := &model.JavaFile{
		Path:      "q3.java",
		FuncLines: map[string]int{"mid": 101},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectViolation(t, ruleViolations(CheckFuncLinesJava, q3, nil, nil), "Q3")

	// short func → no violation
	ok := &model.JavaFile{
		Path:      "ok.java",
		FuncLines: map[string]int{"small": 10},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectNoViolation(t, ruleViolations(CheckFuncLinesJava, ok, nil, nil))

	// non-Java file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckFuncLinesJava, &model.GoFile{Path: "x.go"}, nil, nil))
}
