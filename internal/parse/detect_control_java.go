//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Java 함수 body의 depth-1 자식을 순회하여 control/loop@d1/switch@d1를 판별
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// detectControlJava inspects the depth-1 statements of a method's body and
// reports the control structure ("selection"/"iteration"/"sequence") together
// with whether a loop or switch appears at depth 1.
func detectControlJava(funcNode *sitter.Node) (control string, hasLoop bool, hasSwitch bool) {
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
		case "for_statement", "enhanced_for_statement", "while_statement", "do_statement":
			hasLoop = true
		case "switch_expression":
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
