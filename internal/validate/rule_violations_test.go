//ff:func feature=validate type=util control=sequence
//ff:what test: ruleViolations
package validate

import (
	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func ruleViolations(fn func(toulmin.Context, toulmin.Specs) (float64, any), sf model.SourceFile, cb *model.Codebook, backing toulmin.Spec) []model.Violation {
	g := &ValidateGround{File: sf, Codebook: cb, HasChecked: true}
	ok, ev := callRule(fn, g, backing)
	if !ok || ev == nil {
		return nil
	}
	return ev.([]model.Violation)
}
