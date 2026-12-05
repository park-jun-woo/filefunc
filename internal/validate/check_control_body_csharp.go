//ff:func feature=validate type=rule control=iteration dimension=1
//ff:what Q4 C# 전용 — CSharpFile.Q4Violations에서 PURE 10줄 초과 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// CheckControlBodyCSharp returns (+1, []model.Violation) if a C# control body's
// PURE lines exceed 10. Uses pre-computed Q4Violations from the tree-sitter parse step.
func CheckControlBodyCSharp(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	sf := groundOf(ctx, specs).File
	cf, ok := sf.(*model.CSharpFile)
	if !ok {
		return -1.0, nil
	}

	var violations []model.Violation
	for _, q := range cf.Q4Violations {
		if q.PureLines > 10 {
			violations = append(violations, model.Violation{
				File:  cf.Path,
				Rule:  "Q4",
				Level: "ERROR",
				Message: fmt.Sprintf("func %s: %s body at line %d has %d PURE lines; extract to sequence func (max 10)",
					q.FuncName, q.StmtType, q.Line, q.PureLines),
			})
		}
	}

	if len(violations) > 0 {
		return 1.0, violations
	}
	return -1.0, nil
}
