//ff:func feature=validate type=rule control=sequence
//ff:what F7 defeater — const/var 전용 파일은 F1에서 예외
//ff:why const-only files have no func to validate
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// IsConstOnlyDefeater returns +1 if the file contains only const/var declarations, -1 otherwise.
// Used as a defeater against F1.
func IsConstOnlyDefeater(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {
	sf := groundOf(ctx, specs).File
	if len(sf.GetFuncs()) == 0 && len(sf.GetTypes()) == 0 && len(sf.GetMethods()) == 0 && !sf.GetHasInit() {
		return 1.0, nil
	}
	return -1.0, nil
}
