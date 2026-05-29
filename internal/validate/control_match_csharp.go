//ff:func feature=validate type=rule control=sequence
//ff:what C# 전용 제어 구조 일치 검증 — CSharpFile 필드로 A10-A14 판정
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
)

// ControlMatchCSharp returns (true, []model.Violation) if the declared control
// annotation does not match the actual C# control structure at depth 1.
func ControlMatchCSharp(claim any, ground any, backing any) (bool, any) {
	b := backing.(*ControlMatchBacking)
	sf := ground.(*ValidateGround).File
	cf, ok := sf.(*model.CSharpFile)
	if !ok {
		return false, nil
	}
	ann := cf.GetAnnotation()
	if ann == nil || ann.Func["control"] != b.Control {
		return false, nil
	}

	if b.MustHave != "" {
		if !hasCSharpControl(cf, b.MustHave) {
			return true, []model.Violation{{
				File:    cf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return false, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControlCSharp(cf, b)
	}

	return false, nil
}
