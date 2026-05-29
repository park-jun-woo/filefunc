//ff:func feature=parse type=util control=selection
//ff:what Rust 노드(필요 시 expression_statement 언랩)의 제어 종류(loop/match/기타)를 반환
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// rustControlKind returns "loop" for iteration expressions, "match" for
// match expressions (switch-equivalent), or "" otherwise. Rust control
// constructs are expressions that may be wrapped in an expression_statement, so
// it unwraps a single-child expression_statement before classifying.
func rustControlKind(n *sitter.Node) string {
	if n.Type() == "expression_statement" && n.NamedChildCount() == 1 {
		n = n.NamedChild(0)
	}
	switch n.Type() {
	case "for_expression", "while_expression", "loop_expression":
		return "loop"
	case "match_expression":
		return "match"
	}
	return ""
}
