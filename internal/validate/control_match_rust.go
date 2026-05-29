//ff:func feature=validate type=rule control=sequence
//ff:what Rust 전용 제어 구조 일치 검증 — RustFile 필드로 A10-A14 판정
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
)

// ControlMatchRust returns (true, []model.Violation) if the declared control
// annotation does not match the actual Rust control structure at depth 1.
func ControlMatchRust(claim any, ground any, backing any) (bool, any) {
	b := backing.(*ControlMatchBacking)
	sf := ground.(*ValidateGround).File
	rf, ok := sf.(*model.RustFile)
	if !ok {
		return false, nil
	}
	ann := rf.GetAnnotation()
	if ann == nil || ann.Func["control"] != b.Control {
		return false, nil
	}

	if b.MustHave != "" {
		if !hasRustControl(rf, b.MustHave) {
			return true, []model.Violation{{
				File:    rf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return false, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControlRust(rf, b)
	}

	return false, nil
}
