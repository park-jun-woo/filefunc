//ff:func feature=parse type=parser control=sequence
//ff:what 노드의 start/end row로부터 차지하는 라인 수 계산
package tsitter

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// NodeLines returns the number of source lines a node spans, inclusive of both
// its start and end rows.
func NodeLines(node *sitter.Node) int {
	start := node.StartPoint().Row
	end := node.EndPoint().Row
	return int(end-start) + 1
}
