//ff:func feature=validate type=rule control=selection
//ff:what 코드북과 어노테이션의 교차 적합성을 검증하여 violation 반환
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// InCodebook returns (+1, []model.Violation) if codebook and annotation values are inconsistent.
func InCodebook(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	b := specs.Find("InCodebook").(*InCodebookBacking)
	g := groundOf(ctx, specs)
	sf := g.File
	cb := g.Codebook
	if cb == nil || sf.GetAnnotation() == nil {
		return -1.0, nil
	}

	switch b.Direction {
	case "value→codebook":
		return checkValuesInCodebook(sf, cb, b.Rule)
	case "codebook→annotation":
		return checkCodebookInAnnotation(sf, cb, b.Rule)
	}
	return -1.0, nil
}
