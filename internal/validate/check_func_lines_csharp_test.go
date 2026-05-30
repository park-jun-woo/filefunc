//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckFuncLinesCSharp
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckFuncLinesCSharp(t *testing.T) {
	// func over 1000 lines → Q2 violation
	q2 := &model.CSharpFile{Path: "q2.cs", FuncLines: map[string]int{"big": 1001}}
	expectViolation(t, ruleViolations(CheckFuncLinesCSharp, q2, nil, nil), "Q2")

	// sequence func over 100 lines → Q3 violation
	q3 := &model.CSharpFile{
		Path:      "q3.cs",
		FuncLines: map[string]int{"mid": 101},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectViolation(t, ruleViolations(CheckFuncLinesCSharp, q3, nil, nil), "Q3")

	// short func → no violation
	ok := &model.CSharpFile{
		Path:      "ok.cs",
		FuncLines: map[string]int{"small": 10},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectNoViolation(t, ruleViolations(CheckFuncLinesCSharp, ok, nil, nil))

	// non-C# file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckFuncLinesCSharp, &model.GoFile{Path: "x.go"}, nil, nil))
}
