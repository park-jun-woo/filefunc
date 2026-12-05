//ff:func feature=validate type=rule control=sequence
//ff:what A7 TypeScript 전용 — //ff:checked 해시와 TypeScriptFile.BodyHash 불일치 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// CheckedHashMatchTypeScript returns (+1, []model.Violation) if the TypeScript file
// has a checked hash annotation that does not match TypeScriptFile.BodyHash.
func CheckedHashMatchTypeScript(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	g := groundOf(ctx, specs)
	if !g.HasChecked {
		return -1.0, nil
	}
	sf := g.File
	tf, ok := sf.(*model.TypeScriptFile)
	if !ok {
		return -1.0, nil
	}
	ann := tf.GetAnnotation()
	if ann == nil || len(ann.Checked) == 0 {
		return -1.0, nil
	}

	savedHash := ann.Checked["hash"]
	if savedHash == "" {
		return -1.0, nil
	}

	if savedHash != tf.BodyHash {
		return 1.0, []model.Violation{{
			File:    tf.GetPath(),
			Rule:    "A7",
			Level:   "ERROR",
			Message: fmt.Sprintf("checked hash mismatch: saved=%s current=%s (run filefunc llmc to re-verify)", savedHash, tf.BodyHash),
		}}
	}
	return -1.0, nil
}
