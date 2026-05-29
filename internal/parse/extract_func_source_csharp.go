//ff:func feature=parse type=parser control=sequence
//ff:what C# 파일에서 첫 번째 함수류 노드의 전체 소스(시그니처+body)를 tree-sitter로 추출
package parse

import (
	"os"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// ExtractFuncSourceCSharp extracts the full source text (signature + body) of
// the first function-like node in a C# file, using the same node the parse
// stage hashes so llmc and parse agree. Returns "" if no function is found.
func ExtractFuncSourceCSharp(path string) (string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	lang := tsitter.CSharpLanguage()
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		return "", err
	}
	defer tree.Close()

	first := firstCSharpFuncNode(tree.RootNode(), lang)
	if first == nil {
		return "", nil
	}
	return first.Content(src), nil
}
