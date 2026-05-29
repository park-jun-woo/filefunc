//ff:func feature=validate type=rule control=sequence
//ff:what A7 Java 전용 — //ff:checked 해시와 JavaFile.BodyHash 불일치 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// CheckedHashMatchJava returns (true, []model.Violation) if the Java file
// has a checked hash annotation that does not match JavaFile.BodyHash.
func CheckedHashMatchJava(claim any, ground any, backing any) (bool, any) {
	g := ground.(*ValidateGround)
	if !g.HasChecked {
		return false, nil
	}
	sf := g.File
	jf, ok := sf.(*model.JavaFile)
	if !ok {
		return false, nil
	}
	ann := jf.GetAnnotation()
	if ann == nil || len(ann.Checked) == 0 {
		return false, nil
	}

	savedHash := ann.Checked["hash"]
	if savedHash == "" {
		return false, nil
	}

	if savedHash != jf.BodyHash {
		return true, []model.Violation{{
			File:    jf.GetPath(),
			Rule:    "A7",
			Level:   "ERROR",
			Message: fmt.Sprintf("checked hash mismatch: saved=%s current=%s (run filefunc llmc to re-verify)", savedHash, jf.BodyHash),
		}}
	}
	return false, nil
}
