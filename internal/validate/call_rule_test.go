//ff:func feature=validate type=util control=sequence
//ff:what test: callRule — ground·backing으로 맥락과 specs를 만들어 rule을 부르고 verdict > 0 여부와 evidence 반환
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

func callRule(fn func(toulmin.Context, toulmin.Specs) (float64, any), g *ValidateGround, backing toulmin.Spec) (ok bool, evidence any) {
	ctx := toulmin.NewContext()
	ctx.Set("ground", g)
	specs := toulmin.Specs{groundInput()}
	if backing != nil {
		specs = append(specs, backing)
	}
	return holds(fn(ctx, specs))
}
