//ff:func feature=parse type=parser control=sequence
//ff:what Rust 소스 바이트를 tree-sitter로 파싱하여 RustResult 추출 결과를 생성
package parse

import (
	"strings"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// parseRustSource parses Rust source bytes with tree-sitter and extracts the
// structural fields needed to build a model.RustFile.
func parseRustSource(path string, src []byte) (RustResult, error) {
	lang := tsitter.RustLanguage()
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		return RustResult{}, err
	}
	defer tree.Close()
	root := tree.RootNode()

	funcs, methods := classifyRustFuncs(root, src)

	r := RustResult{
		Path:      path,
		Module:    firstOrEmpty(queryRustNames(rustModQuery, root, lang, src)),
		Funcs:     funcs,
		Types:     queryRustNames(rustTypeQuery, root, lang, src),
		Methods:   methods,
		Vars:      queryRustNames(rustConstQuery, root, lang, src),
		Calls:     queryRustNames(rustCallQuery, root, lang, src),
		Imports:   queryRustNames(rustUseQuery, root, lang, src),
		Lines:     strings.Count(string(src), "\n") + 1,
		MaxDepth:  tsitter.MaxDepth(root, 0),
		FuncLines: rustFuncLines(root, lang, src),
		IsTest:    isTestFileRust(path, src),
	}

	first := firstRustFuncNode(root, lang)
	r.Control, r.HasLoopAtDepth1, r.HasSwitchAtDepth1 = detectControlRust(first)
	if first != nil {
		r.BodyHash = tsitter.BodyHash(first, src)
	}

	return r, nil
}
