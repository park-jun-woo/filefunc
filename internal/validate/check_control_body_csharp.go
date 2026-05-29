//ff:func feature=validate type=rule control=iteration dimension=1
//ff:what Q4 C# 전용 — CSharpFile.Q4Violations에서 PURE 10줄 초과 시 violation 반환
package validate

import (
	"fmt"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// CheckControlBodyCSharp returns (true, []model.Violation) if a C# control body's
// PURE lines exceed 10. Uses pre-computed Q4Violations from the tree-sitter parse step.
func CheckControlBodyCSharp(claim any, ground any, backing any) (bool, any) {
	sf := ground.(*ValidateGround).File
	cf, ok := sf.(*model.CSharpFile)
	if !ok {
		return false, nil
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
		return true, violations
	}
	return false, nil
}
