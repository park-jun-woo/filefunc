//ff:func feature=validate type=rule control=sequence
//ff:what 선언된 제어 구조와 AST 실체가 불일치하면 violation 반환
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// ControlMatch returns (+1, []model.Violation) if the declared control annotation
// does not match the actual AST control structure at depth 1.
func ControlMatch(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("ControlMatch").(*ControlMatchBacking)
	sf := groundOf(ctx, specs).File
	ann := sf.GetAnnotation()
	if len(sf.GetFuncs()) == 0 || ann == nil {
		return -1.0, nil
	}
	if ann.Func["control"] != b.Control {
		return -1.0, nil
	}

	if b.MustHave != "" {
		actual := parse.DetectControl(sf.GetPath())
		if actual != b.Control {
			return 1.0, []model.Violation{{
				File:    sf.GetPath(),
				Rule:    b.Rule,
				Level:   "ERROR",
				Message: b.Message,
			}}
		}
		return -1.0, nil
	}

	if b.MustNotHave != "" {
		return checkForbiddenControl(sf, b)
	}

	return -1.0, nil
}
