//ff:func feature=parse type=util control=sequence
//ff:what Rust function_item가 impl/trait 블록 내부(메서드)인지 부모 노드 타입으로 판별
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// isRustMethodContext reports whether a function_item is a method, i.e. it lives
// in a declaration_list whose owner is an impl_item or trait_item. Functions in
// a mod_item's or source_file's declaration list are free functions.
func isRustMethodContext(fn *sitter.Node) bool {
	parent := fn.Parent()
	if parent == nil || parent.Type() != "declaration_list" {
		return false
	}
	owner := parent.Parent()
	if owner == nil {
		return false
	}
	return owner.Type() == "impl_item" || owner.Type() == "trait_item"
}
