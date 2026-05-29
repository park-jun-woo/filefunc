//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckFuncLinesTypeScript
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckFuncLinesTypeScript(t *testing.T) {
	// func over 1000 lines → Q2 violation
	q2 := &model.TypeScriptFile{Path: "q2.ts", FuncLines: map[string]int{"big": 1001}}
	expectViolation(t, ruleViolations(CheckFuncLinesTypeScript, q2, nil, nil), "Q2")

	// sequence func over 100 lines → Q3 violation
	q3 := &model.TypeScriptFile{
		Path:      "q3.ts",
		FuncLines: map[string]int{"mid": 101},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectViolation(t, ruleViolations(CheckFuncLinesTypeScript, q3, nil, nil), "Q3")

	// short func → no violation
	ok := &model.TypeScriptFile{
		Path:      "ok.ts",
		FuncLines: map[string]int{"small": 10},
		Annotation: &model.Annotation{
			Func: map[string]string{"control": "sequence"},
		},
	}
	expectNoViolation(t, ruleViolations(CheckFuncLinesTypeScript, ok, nil, nil))

	// non-TypeScript file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckFuncLinesTypeScript, &model.GoFile{Path: "x.go"}, nil, nil))
}
