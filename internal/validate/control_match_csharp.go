//ff:func feature=validate type=rule control=sequence
//ff:what C# 전용 제어 구조 일치 검증 — CSharpFile 필드로 A10-A14 판정
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// ControlMatchCSharp returns (+1, []model.Violation) if the declared control
// annotation does not match the actual C# control structure at depth 1.
func ControlMatchCSharp(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("ControlMatch").(*ControlMatchBacking)
	sf := groundOf(ctx, specs).File
	cf, ok := sf.(*model.CSharpFile)
	if !ok {
		return -1.0, nil
	}
	ann := cf.GetAnnotation()
	if ann == nil || ann.Func["control"] != b.Control {
		return -1.0, nil
	}

	if b.MustHave != "" {
		if !hasCSharpControl(cf, b.MustHave) {
			return 1.0, []model.Violation{{
				File:    cf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return -1.0, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControlCSharp(cf, b)
	}

	return -1.0, nil
}
