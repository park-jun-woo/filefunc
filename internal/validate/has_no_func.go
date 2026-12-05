//ff:func feature=validate type=rule control=sequence
//ff:what func 없는 파일 defeater — A9~A16, Q1 등 func 전용 룰에서 예외
//ff:why annotation/control rules only apply to files with funcs
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// HasNoFunc returns +1 if the file has no funcs or no annotation, -1 otherwise.
// Used as a defeater against control/dimension/annotation rules.
func HasNoFunc(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	sf := groundOf(ctx, specs).File
	if len(sf.GetFuncs()) == 0 || sf.GetAnnotation() == nil {
		return 1.0, nil
	}
	return -1.0, nil
}
