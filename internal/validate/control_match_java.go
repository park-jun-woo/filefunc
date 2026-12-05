//ff:func feature=validate type=rule control=sequence
//ff:what Java 전용 제어 구조 일치 검증 — JavaFile 필드로 A10-A14 판정
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// ControlMatchJava returns (+1, []model.Violation) if the declared control
// annotation does not match the actual Java control structure at depth 1.
func ControlMatchJava(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("ControlMatch").(*ControlMatchBacking)
	sf := groundOf(ctx, specs).File
	jf, ok := sf.(*model.JavaFile)
	if !ok {
		return -1.0, nil
	}
	ann := jf.GetAnnotation()
	if ann == nil || ann.Func["control"] != b.Control {
		return -1.0, nil
	}

	if b.MustHave != "" {
		if !hasJavaControl(jf, b.MustHave) {
			return 1.0, []model.Violation{{
				File:    jf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return -1.0, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControlJava(jf, b)
	}

	return -1.0, nil
}
