//ff:func feature=validate type=util control=selection
//ff:what C# 파일에서 지정된 제어 구조가 depth 1에 존재하는지 판별
package validate

import "github.com/park-jun-woo/filefunc/internal/model"

// hasCSharpControl checks if the given control kind exists at depth 1 in a CSharpFile.
func hasCSharpControl(cf *model.CSharpFile, kind string) bool {
	switch kind {
	case "switch":
		return cf.HasSwitchAtDepth1
	case "loop":
		return cf.HasLoopAtDepth1
	}
	return false
}
