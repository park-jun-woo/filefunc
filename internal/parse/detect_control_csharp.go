//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what C# 함수 body의 depth-1 자식을 순회하여 control/loop@d1/switch@d1를 판별
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// detectControlCSharp inspects the depth-1 statements of a function's body and
// reports the control structure ("selection"/"iteration"/"sequence") together
// with whether a loop or switch appears at depth 1.
func detectControlCSharp(funcNode *sitter.Node) (control string, hasLoop bool, hasSwitch bool) {
	control = "sequence"
	if funcNode == nil {
		return control, false, false
	}
	body := funcNode.ChildByFieldName("body")
	if body == nil {
		return control, false, false
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		switch body.NamedChild(i).Type() {
		case "for_statement", "foreach_statement", "while_statement", "do_statement":
			hasLoop = true
		case "switch_statement":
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
