//ff:func feature=validate type=rule control=sequence
//ff:what Java 전용 제어 구조 일치 검증 — JavaFile 필드로 A10-A14 판정
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
)

// ControlMatchJava returns (true, []model.Violation) if the declared control
// annotation does not match the actual Java control structure at depth 1.
func ControlMatchJava(claim any, ground any, backing any) (bool, any) {
	b := backing.(*ControlMatchBacking)
	sf := ground.(*ValidateGround).File
	jf, ok := sf.(*model.JavaFile)
	if !ok {
		return false, nil
	}
	ann := jf.GetAnnotation()
	if ann == nil || ann.Func["control"] != b.Control {
		return false, nil
	}

	if b.MustHave != "" {
		if !hasJavaControl(jf, b.MustHave) {
			return true, []model.Violation{{
				File:    jf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return false, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControlJava(jf, b)
	}

	return false, nil
}
