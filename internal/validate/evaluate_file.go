//ff:func feature=validate type=engine control=iteration dimension=1
//ff:what 단일 파일에 대해 toulmin graph를 실행하고 verdict > 0인 룰의 evidence에서 위반을 수집
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// evaluateFile runs the defeats graph on a single file and collects violations
// from the evidence returned by each rule function. The ground is stored in a
// fresh context under "ground", where groundInput binds the rule input.
func evaluateFile(sf model.SourceFile, cb *model.Codebook, ground *ValidateGround) []model.Violation {
	graph := selectGraph(sf)
	ctx := toulmin.NewContext()
	ctx.Set("ground", ground)
	results, err := graph.Evaluate(ctx)
	if err != nil {
		return []model.Violation{{
			File:    sf.GetPath(),
			Rule:    "EVAL",
			Level:   "ERROR",
			Message: err.Error(),
		}}
	}
	var violations []model.Violation
	for _, r := range results {
		vs, ok := r.Evidence.([]model.Violation)
		if r.Verdict > 0 && ok {
			violations = append(violations, vs...)
		}
	}
	return violations
}
