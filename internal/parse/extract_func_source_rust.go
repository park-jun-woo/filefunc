//ff:func feature=parse type=parser control=sequence
//ff:what Rust 파일에서 첫 번째 function_item의 전체 소스(시그니처+body)를 tree-sitter로 추출
package parse

import (
	"os"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// ExtractFuncSourceRust extracts the full source text (signature + body) of the
// first function_item in a Rust file, using the same node the parse stage
// hashes so llmc and parse agree. Returns "" if no function is found.
func ExtractFuncSourceRust(path string) (string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	lang := tsitter.RustLanguage()
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		return "", err
	}
	defer tree.Close()

	first := firstRustFuncNode(tree.RootNode(), lang)
	if first == nil {
		return "", nil
	}
	return first.Content(src), nil
}
