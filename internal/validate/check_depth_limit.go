//ff:func feature=validate type=rule control=sequence
//ff:what Q1 toulmin rule — nesting depth 상한 위반 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// RuleQ1 returns (+1, []model.Violation) if the file violates Q1 (nesting depth exceeds limit).
func CheckDepthLimit(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	sf := groundOf(ctx, specs).File
	limit := depthLimit(sf)
	if sf.GetMaxDepth() > limit {
		return 1.0, []model.Violation{{
			File:    sf.GetPath(),
			Rule:    "Q1",
			Level:   "ERROR",
			Message: fmt.Sprintf("nesting depth %d exceeds maximum of %d", sf.GetMaxDepth(), limit),
		}}
	}
	return -1.0, nil
}
