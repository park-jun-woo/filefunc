//ff:func feature=parse type=parser control=sequence
//ff:what Java 소스 바이트를 tree-sitter로 파싱하여 JavaResult 추출 결과를 생성
package parse

import (
	"strings"

	"github.com/park-jun-woo/filefunc/internal/parse/tsitter"
)

// parseJavaSource parses Java source bytes with tree-sitter and extracts the
// structural fields needed to build a model.JavaFile.
func parseJavaSource(path string, src []byte) (JavaResult, error) {
	lang := tsitter.JavaLanguage()
	tree, err := tsitter.ParseSource(src, lang)
	if err != nil {
		return JavaResult{}, err
	}
	defer tree.Close()
	root := tree.RootNode()

	r := JavaResult{
		Path:         path,
		Module:       firstOrEmpty(queryJavaNames(javaPackageQuery, root, lang, src)),
		Funcs:        nil,
		Classes:      queryJavaNames(javaClassQuery, root, lang, src),
		Interfaces:   queryJavaNames(javaInterfaceQuery, root, lang, src),
		Methods:      queryJavaNames(javaMethodQuery, root, lang, src),
		Constructors: queryJavaNames(javaConstructorQuery, root, lang, src),
		Vars:         extractConstFieldsJava(root, lang, src),
		Calls:        queryJavaNames(javaCallQuery, root, lang, src),
		Imports:      queryJavaNames(javaImportQuery, root, lang, src),
		Lines:        strings.Count(string(src), "\n") + 1,
		MaxDepth:     tsitter.MaxDepth(root, 0),
		FuncLines:    javaFuncLines(root, lang, src),
	}

	first := firstJavaFuncNode(root, lang)
	r.Control, r.HasLoopAtDepth1, r.HasSwitchAtDepth1 = detectControlJava(first)
	if first != nil {
		r.BodyHash = tsitter.BodyHash(first, src)
	}

	return r, nil
}
