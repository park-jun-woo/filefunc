//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: TestAppendConstVarName
package parse

import (
	"testing"

	sitter "github.com/smacker/go-tree-sitter"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

func TestAppendConstVarName(t *testing.T) {
	lang := tsitter.CSharpLanguage()
	src := []byte(`class C {
    const int MAX = 1;
}`)
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	query, err := sitter.NewQuery([]byte(csharpConstFieldQuery), lang)
	if err != nil {
		t.Fatalf("NewQuery: %v", err)
	}
	defer query.Close()
	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(query, tree.RootNode())

	var names []string
	for {
		match, ok := cursor.NextMatch()
		if !ok {
			break
		}
		match = cursor.FilterPredicates(match, src)
		names = appendConstVarName(names, match, query, src)
	}
	if len(names) != 1 || names[0] != "MAX" {
		t.Errorf("names = %v, want [MAX]", names)
	}
}
