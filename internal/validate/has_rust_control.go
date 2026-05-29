//ff:func feature=validate type=util control=selection
//ff:what Rust 파일에서 지정된 제어 구조가 depth 1에 존재하는지 판별 (match=switch)
package validate

import "github.com/park-jun-woo/filefunc/internal/model"

// hasRustControl checks if the given control kind exists at depth 1 in a RustFile.
// match_expression is treated as switch.
func hasRustControl(rf *model.RustFile, kind string) bool {
	switch kind {
	case "switch":
		return rf.HasSwitchAtDepth1
	case "loop":
		return rf.HasLoopAtDepth1
	}
	return false
}
