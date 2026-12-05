//ff:func feature=validate type=rule control=sequence
//ff:what TypeScript 전용 제어 구조 일치 검증 — TypeScriptFile 필드로 A10-A14 판정
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// ControlMatchTypeScript returns (+1, []model.Violation) if the declared control
// annotation does not match the actual TypeScript control structure at depth 1.
func ControlMatchTypeScript(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("ControlMatch").(*ControlMatchBacking)
	sf := groundOf(ctx, specs).File
	tf, ok := sf.(*model.TypeScriptFile)
	if !ok {
		return -1.0, nil
	}
	ann := tf.GetAnnotation()
	if ann == nil || ann.Func["control"] != b.Control {
		return -1.0, nil
	}

	if b.MustHave != "" {
		if !hasTypeScriptControl(tf, b.MustHave) {
			return 1.0, []model.Violation{{
				File:    tf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return -1.0, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControlTypeScript(tf, b)
	}

	return -1.0, nil
}
