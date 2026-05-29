//ff:func feature=validate type=util control=sequence
//ff:what test: TestCheckControlBodyTypeScript
package validate

import (
	"testing"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func TestCheckControlBodyTypeScript(t *testing.T) {
	// PURE lines over 10 → Q4 violation
	over := &model.TypeScriptFile{
		Path: "over.ts",
		Q4Violations: []model.Q4Result{
			{FuncName: "f", StmtType: "for", PureLines: 11, Line: 3},
		},
	}
	expectViolation(t, ruleViolations(CheckControlBodyTypeScript, over, nil, nil), "Q4")

	// PURE lines within limit → no violation
	ok := &model.TypeScriptFile{
		Path: "ok.ts",
		Q4Violations: []model.Q4Result{
			{FuncName: "g", StmtType: "for", PureLines: 10, Line: 3},
		},
	}
	expectNoViolation(t, ruleViolations(CheckControlBodyTypeScript, ok, nil, nil))

	// non-TypeScript file → returns (false, nil)
	expectNoViolation(t, ruleViolations(CheckControlBodyTypeScript, &model.GoFile{Path: "x.go"}, nil, nil))
}
