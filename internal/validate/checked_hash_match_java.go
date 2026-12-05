//ff:func feature=validate type=rule control=sequence
//ff:what A7 Java 전용 — //ff:checked 해시와 JavaFile.BodyHash 불일치 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// CheckedHashMatchJava returns (+1, []model.Violation) if the Java file
// has a checked hash annotation that does not match JavaFile.BodyHash.
func CheckedHashMatchJava(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	g := groundOf(ctx, specs)
	if !g.HasChecked {
		return -1.0, nil
	}
	sf := g.File
	jf, ok := sf.(*model.JavaFile)
	if !ok {
		return -1.0, nil
	}
	ann := jf.GetAnnotation()
	if ann == nil || len(ann.Checked) == 0 {
		return -1.0, nil
	}

	savedHash := ann.Checked["hash"]
	if savedHash == "" {
		return -1.0, nil
	}

	if savedHash != jf.BodyHash {
		return 1.0, []model.Violation{{
			File:    jf.GetPath(),
			Rule:    "A7",
			Level:   "ERROR",
			Message: fmt.Sprintf("checked hash mismatch: saved=%s current=%s (run filefunc llmc to re-verify)", savedHash, jf.BodyHash),
		}}
	}
	return -1.0, nil
}
