//ff:func feature=validate type=rule control=sequence
//ff:what Python 전용 제어 구조 일치 검증 — PythonFile 필드로 A10-A14 판정
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// ControlMatchPython returns (+1, []model.Violation) if the declared control
// annotation does not match the actual Python control structure at depth 1.
func ControlMatchPython(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("ControlMatch").(*ControlMatchBacking)
	sf := groundOf(ctx, specs).File
	pf, ok := sf.(*model.PythonFile)
	if !ok {
		return -1.0, nil
	}
	ann := pf.GetAnnotation()
	if ann == nil || ann.Func["control"] != b.Control {
		return -1.0, nil
	}

	if b.MustHave != "" {
		if !hasPythonControl(pf, b.MustHave) {
			return 1.0, []model.Violation{{
				File:    pf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return -1.0, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControlPython(pf, b)
	}

	return -1.0, nil
}
