//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what C# 함수류 노드별 이름→라인 수 맵을 tree-sitter로 계산
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// csharpFuncLines maps each function-like node's name to the number of source
// lines it spans (method, constructor, and local function).
func csharpFuncLines(root *sitter.Node, lang *sitter.Language, src []byte) map[string]int {
	pattern := `[(method_declaration) @f (constructor_declaration) @f (local_function_statement) @f]`
	nodes, err := tsitter.RunQuery(pattern, root, lang)
	if err != nil {
		return nil
	}
	result := make(map[string]int, len(nodes))
	for _, n := range nodes {
		name := n.ChildByFieldName("name")
		if name == nil {
			continue
		}
		result[name.Content(src)] = tsitter.NodeLines(n)
	}
	return result
}
