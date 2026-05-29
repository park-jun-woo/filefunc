//ff:func feature=parse type=parser control=sequence
//ff:what Rust function_item를 부모 추적으로 자유 함수(func)와 impl/trait 메서드(method)로 분류
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// classifyRustFuncs walks the tree and splits function_item nodes into free
// functions and methods. A function_item is a method when it sits inside an
// impl_item or trait_item declaration_list; otherwise it is a free function
// (file/module direct). Returns names in source order.
func classifyRustFuncs(root *sitter.Node, src []byte) (funcs []string, methods []string) {
	var visit func(n *sitter.Node)
	visit = func(n *sitter.Node) {
		for i := 0; i < int(n.NamedChildCount()); i++ {
			child := n.NamedChild(i)
			if child.Type() == "function_item" {
				name := child.ChildByFieldName("name")
				if name != nil {
					if isRustMethodContext(child) {
						methods = append(methods, name.Content(src))
					} else {
						funcs = append(funcs, name.Content(src))
					}
				}
			}
			visit(child)
		}
	}
	visit(root)
	return funcs, methods
}
