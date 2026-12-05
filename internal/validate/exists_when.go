//ff:func feature=validate type=rule control=sequence
//ff:what 전제 조건 충족 시 대상이 존재하지 않으면 violation 반환
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// ExistsWhen returns (+1, []model.Violation) if a precondition is met but the required target is missing.
func ExistsWhen(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("ExistsWhen").(*ExistsWhenBacking)
	sf := groundOf(ctx, specs).File

	if !checkWhen(sf, b.When) {
		return -1.0, nil
	}
	if checkNeed(sf, b.Need) {
		return -1.0, nil
	}
	return 1.0, []model.Violation{{
		File:    sf.GetPath(),
		Rule:    b.Rule,
		Level:   b.Level,
		Message: b.Message,
	}}
}
