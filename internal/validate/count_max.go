//ff:func feature=validate type=rule control=sequence
//ff:what 파일 내 항목 수가 상한을 초과하면 violation 반환
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// CountMax returns (+1, []model.Violation) if the count of the specified field exceeds Max.
func CountMax(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("CountMax").(*CountMaxBacking)
	sf := groundOf(ctx, specs).File
	if countField(sf, b.Field) > b.Max {
		return 1.0, []model.Violation{{
			File:    sf.GetPath(),
			Rule:    b.Rule,
			Level:   "ERROR",
			Message: b.Message,
		}}
	}
	return -1.0, nil
}
