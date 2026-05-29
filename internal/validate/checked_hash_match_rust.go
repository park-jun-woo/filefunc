//ff:func feature=validate type=rule control=sequence
//ff:what A7 Rust 전용 — //ff:checked 해시와 RustFile.BodyHash 불일치 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// CheckedHashMatchRust returns (true, []model.Violation) if the Rust file
// has a checked hash annotation that does not match RustFile.BodyHash.
func CheckedHashMatchRust(claim any, ground any, backing any) (bool, any) {
	g := ground.(*ValidateGround)
	if !g.HasChecked {
		return false, nil
	}
	sf := g.File
	rf, ok := sf.(*model.RustFile)
	if !ok {
		return false, nil
	}
	ann := rf.GetAnnotation()
	if ann == nil || len(ann.Checked) == 0 {
		return false, nil
	}

	savedHash := ann.Checked["hash"]
	if savedHash == "" {
		return false, nil
	}

	if savedHash != rf.BodyHash {
		return true, []model.Violation{{
			File:    rf.GetPath(),
			Rule:    "A7",
			Level:   "ERROR",
			Message: fmt.Sprintf("checked hash mismatch: saved=%s current=%s (run filefunc llmc to re-verify)", savedHash, rf.BodyHash),
		}}
	}
	return false, nil
}
