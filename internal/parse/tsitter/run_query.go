//ff:func feature=parse type=parser control=iteration dimension=2
//ff:what S-expression 쿼리를 트리에 실행하여 캡처된 노드 슬라이스 반환
package tsitter

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// RunQuery executes an S-expression query against root using the given grammar
// and returns every captured node, in match order.
func RunQuery(pattern string, root *sitter.Node, lang *sitter.Language) ([]*sitter.Node, error) {
	query, err := sitter.NewQuery([]byte(pattern), lang)
	if err != nil {
		return nil, err
	}
	defer query.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, root)

	var nodes []*sitter.Node
	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}
		for _, capture := range match.Captures {
			nodes = append(nodes, capture.Node)
		}
	}
	return nodes, nil
}
