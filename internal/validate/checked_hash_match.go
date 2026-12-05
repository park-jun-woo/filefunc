//ff:func feature=validate type=rule control=sequence
//ff:what A7 toulmin rule — //ff:checked 해시 불일치 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// RuleA7 returns (+1, []model.Violation) if the file violates A7 (checked hash mismatch).
func CheckedHashMatch(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	g := groundOf(ctx, specs)
	if !g.HasChecked {
		return -1.0, nil
	}
	sf := g.File
	ann := sf.GetAnnotation()
	if ann == nil || len(ann.Checked) == 0 {
		return -1.0, nil
	}

	savedHash := ann.Checked["hash"]
	if savedHash == "" {
		return -1.0, nil
	}

	currentHash, err := parse.CalcBodyHash(sf.GetPath())
	if err != nil {
		return -1.0, nil
	}

	if savedHash != currentHash {
		return 1.0, []model.Violation{{
			File:    sf.GetPath(),
			Rule:    "A7",
			Level:   "ERROR",
			Message: fmt.Sprintf("checked hash mismatch: saved=%s current=%s (run filefunc llmc to re-verify)", savedHash, currentHash),
		}}
	}
	return -1.0, nil
}
