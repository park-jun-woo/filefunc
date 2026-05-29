//ff:func feature=validate type=rule control=sequence
//ff:what A7 C# 전용 — //ff:checked 해시와 CSharpFile.BodyHash 불일치 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// CheckedHashMatchCSharp returns (true, []model.Violation) if the C# file
// has a checked hash annotation that does not match CSharpFile.BodyHash.
func CheckedHashMatchCSharp(claim any, ground any, backing any) (bool, any) {
	g := ground.(*ValidateGround)
	if !g.HasChecked {
		return false, nil
	}
	sf := g.File
	cf, ok := sf.(*model.CSharpFile)
	if !ok {
		return false, nil
	}
	ann := cf.GetAnnotation()
	if ann == nil || len(ann.Checked) == 0 {
		return false, nil
	}

	savedHash := ann.Checked["hash"]
	if savedHash == "" {
		return false, nil
	}

	if savedHash != cf.BodyHash {
		return true, []model.Violation{{
			File:    cf.GetPath(),
			Rule:    "A7",
			Level:   "ERROR",
			Message: fmt.Sprintf("checked hash mismatch: saved=%s current=%s (run filefunc llmc to re-verify)", savedHash, cf.BodyHash),
		}}
	}
	return false, nil
}
