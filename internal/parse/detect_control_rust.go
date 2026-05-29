//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Rust 함수 body의 depth-1 자식을 순회하여 control/loop@d1/match@d1를 판별
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// detectControlRust inspects the depth-1 statements of a function's body and
// reports the control structure ("selection"/"iteration"/"sequence") together
// with whether a loop or match (switch-equivalent) appears at depth 1. Rust
// control constructs are expressions, so they may be wrapped in an
// expression_statement.
func detectControlRust(funcNode *sitter.Node) (control string, hasLoop bool, hasSwitch bool) {
	control = "sequence"
	if funcNode == nil {
		return control, false, false
	}
	body := funcNode.ChildByFieldName("body")
	if body == nil {
		return control, false, false
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		switch rustControlKind(body.NamedChild(i)) {
		case "loop":
			hasLoop = true
		case "match":
			hasSwitch = true
		}
	}
	if hasSwitch {
		control = "selection"
	} else if hasLoop {
		control = "iteration"
	}
	return control, hasLoop, hasSwitch
}
