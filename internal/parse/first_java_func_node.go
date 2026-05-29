//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Java 트리에서 가장 먼저 등장하는 함수류 노드(메서드/생성자)를 반환
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// firstJavaFuncNode returns the earliest function-like declaration node
// (method or constructor) in the tree, or nil if none.
func firstJavaFuncNode(root *sitter.Node, lang *sitter.Language) *sitter.Node {
	pattern := `[(method_declaration) @f (constructor_declaration) @f]`
	nodes, err := tsitter.RunQuery(pattern, root, lang)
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
