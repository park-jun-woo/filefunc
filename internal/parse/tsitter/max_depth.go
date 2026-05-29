//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what 노드 하위의 block 중첩 최대 깊이를 named-node 순회로 계산
package tsitter

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// MaxDepth returns the maximum "block" nesting depth under node. A child named
// "block" increments the running depth; all other named children are walked at
// the same depth. The deepest path wins.
func MaxDepth(node *sitter.Node, current int) int {
	depth := current
	count := int(node.NamedChildCount())
	for i := 0; i < count; i++ {
		child := node.NamedChild(i)
		next := current
		if child.Type() == "block" {
			next = current + 1
		}
		if d := MaxDepth(child, next); d > depth {
			depth = d
		}
	}
	return depth
}
