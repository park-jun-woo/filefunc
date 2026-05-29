//ff:func feature=parse type=parser control=sequence
//ff:what C# 소스 바이트를 tree-sitter로 파싱하여 CSharpResult 추출 결과를 생성
package parse

import (
	"strings"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// parseCSharpSource parses C# source bytes with tree-sitter and extracts the
// structural fields needed to build a model.CSharpFile.
func parseCSharpSource(path string, src []byte) (CSharpResult, error) {
	lang := tsitter.CSharpLanguage()
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		return CSharpResult{}, err
	}
	defer tree.Close()
	root := tree.RootNode()

	r := CSharpResult{
		Path:         path,
		Module:       firstOrEmpty(queryCSharpNames(csharpNamespaceQuery, root, lang, src)),
		Funcs:        queryCSharpNames(csharpLocalFuncQuery, root, lang, src),
		Classes:      queryCSharpNames(csharpClassQuery, root, lang, src),
		Interfaces:   queryCSharpNames(csharpInterfaceQuery, root, lang, src),
		Methods:      queryCSharpNames(csharpMethodQuery, root, lang, src),
		Constructors: queryCSharpNames(csharpConstructorQuery, root, lang, src),
		Vars:         extractConstFieldsCSharp(root, lang, src),
		Calls:        queryCSharpNames(csharpCallQuery, root, lang, src),
		Imports:      queryCSharpNames(csharpUsingQuery, root, lang, src),
		Lines:        strings.Count(string(src), "\n") + 1,
		MaxDepth:     tsitter.MaxDepth(root, 0),
		FuncLines:    csharpFuncLines(root, lang, src),
	}

	first := firstCSharpFuncNode(root, lang)
	r.Control, r.HasLoopAtDepth1, r.HasSwitchAtDepth1 = detectControlCSharp(first)
	if first != nil {
		r.BodyHash = tsitter.BodyHash(first, src)
	}

	return r, nil
}
