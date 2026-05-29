//ff:func feature=parse type=parser control=sequence
//ff:what JavaResult 추출 결과를 model.JavaFile로 변환
package parse

import (
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// buildJavaFile converts a tree-sitter JavaResult into a model.JavaFile.
func buildJavaFile(r JavaResult) *model.JavaFile {
	base := filepath.Base(r.Path)
	isTest := strings.HasSuffix(base, "Test.java") || strings.HasSuffix(base, "Tests.java") ||
		strings.Contains(filepath.ToSlash(r.Path), "/src/test/")

	return &model.JavaFile{
		Path:              r.Path,
		Module:            r.Module,
		Funcs:             r.Funcs,
		Classes:           r.Classes,
		Interfaces:        r.Interfaces,
		Methods:           r.Methods,
		Constructors:      r.Constructors,
		Vars:              r.Vars,
		Lines:             r.Lines,
		MaxDepth:          r.MaxDepth,
		IsTest:            isTest,
		Control:           r.Control,
		HasLoopAtDepth1:   r.HasLoopAtDepth1,
		HasSwitchAtDepth1: r.HasSwitchAtDepth1,
		FuncLines:         r.FuncLines,
		Calls:             r.Calls,
		BodyHash:          r.BodyHash,
	}
}
