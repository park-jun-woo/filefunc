//ff:func feature=validate type=rule control=sequence
//ff:what A16 toulmin rule — dimension= 값이 양의 정수가 아니면 violation 반환
package validate

import (
	"fmt"
	"strconv"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// RuleA16 returns (+1, []model.Violation) if the file violates A16.
func ValidDimension(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	sf := groundOf(ctx, specs).File
	ann := sf.GetAnnotation()
	if len(sf.GetFuncs()) == 0 || ann == nil {
		return -1.0, nil
	}
	dim := ann.Func["dimension"]
	if dim == "" {
		return -1.0, nil
	}
	n, err := strconv.Atoi(dim)
	if err != nil || n < 1 {
		return 1.0, []model.Violation{{
			File:    sf.GetPath(),
			Rule:    "A16",
			Level:   "ERROR",
			Message: fmt.Sprintf("dimension value must be a positive integer, got %q", dim),
		}}
	}
	return -1.0, nil
}
