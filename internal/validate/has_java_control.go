//ff:func feature=validate type=util control=selection
//ff:what Java 파일에서 지정된 제어 구조가 depth 1에 존재하는지 판별
package validate

import "github.com/park-jun-woo/filefunc/internal/model"

// hasJavaControl checks if the given control kind exists at depth 1 in a JavaFile.
func hasJavaControl(jf *model.JavaFile, kind string) bool {
	switch kind {
	case "switch":
		return jf.HasSwitchAtDepth1
	case "loop":
		return jf.HasLoopAtDepth1
	}
	return false
}
