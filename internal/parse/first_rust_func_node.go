//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Rust 트리에서 가장 먼저 등장하는 function_item 노드를 반환
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// firstRustFuncNode returns the earliest function_item node in the tree, or nil
// if none exists.
func firstRustFuncNode(root *sitter.Node, lang *sitter.Language) *sitter.Node {
	nodes, err := tsitter.RunQuery(`(function_item) @f`, root, lang)
	if err != nil {
		return nil
	}
	var first *sitter.Node
	for _, n := range nodes {
		if first == nil || n.StartByte() < first.StartByte() {
			first = n
		}
	}
	return first
}
