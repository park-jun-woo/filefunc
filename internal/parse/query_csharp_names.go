//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what C# 트리에 단일-캡처 쿼리를 실행하여 캡처된 노드의 텍스트 목록을 반환
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// queryCSharpNames runs a single-capture S-expression query and returns the
// source text of every captured node.
func queryCSharpNames(pattern string, root *sitter.Node, lang *sitter.Language, src []byte) []string {
	nodes, err := tsitter.RunQuery(pattern, root, lang)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(nodes))
	for _, n := range nodes {
		names = append(names, n.Content(src))
	}
	return names
}
