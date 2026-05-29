//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what Java final 필드의 변수명만 추출 (#match? 술어 필터 적용)
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// extractConstFieldsJava returns the names of final fields, evaluating the
// #match? predicate so only `final`-modified declarations match.
func extractConstFieldsJava(root *sitter.Node, lang *sitter.Language, src []byte) []string {
	query, err := sitter.NewQuery([]byte(javaConstFieldQuery), lang)
	if err != nil {
		return nil
	}
	defer query.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, root)

	var names []string
	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}
		match = cursor.FilterPredicates(match, src)
		names = appendConstVarName(names, match, query, src)
	}
	return names
}
