//ff:func feature=validate type=util control=sequence
//ff:what rule 입력 ground를 toulmin.Arg로 읽어 *ValidateGround로 반환 — 배선 오류는 panic(엔진이 오류로 보고)
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// groundOf reads the rule input "ground" (bound by groundInput) as *ValidateGround.
// A missing or mistyped input is a graph wiring bug: it panics, and the toulmin
// engine turns the panic into an evaluation error (reported as an EVAL violation).
func groundOf(ctx toulmin.Context, specs toulmin.Specs) *ValidateGround {
	g, err := toulmin.Arg[*ValidateGround](ctx, specs, "ground")
	if err != nil {
		panic(err)
	}
	return g
}
