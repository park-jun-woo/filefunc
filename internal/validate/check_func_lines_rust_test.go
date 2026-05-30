//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckFuncLinesRust
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckFuncLinesRust(t *testing.T) {
	// func over 1000 lines → Q2 violation
	q2 := &model.RustFile{Path: "q2.rs", FuncLines: map[string]int{"big": 1001}}
	expectViolation(t, ruleViolations(CheckFuncLinesRust, q2, nil, nil), "Q2")

	// sequence func over 100 lines → Q3 violation
	q3 := &model.RustFile{
		Path:      "q3.rs",
		FuncLines: map[string]int{"mid": 101},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectViolation(t, ruleViolations(CheckFuncLinesRust, q3, nil, nil), "Q3")

	// short func → no violation
	ok := &model.RustFile{
		Path:      "ok.rs",
		FuncLines: map[string]int{"small": 10},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectNoViolation(t, ruleViolations(CheckFuncLinesRust, ok, nil, nil))

	// non-Rust file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckFuncLinesRust, &model.GoFile{Path: "x.go"}, nil, nil))
}
