//ff:func feature=parse type=parser control=sequence
//ff:what CSharpResult 추출 결과를 model.CSharpFile로 변환
package parse

import (
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/filefunc/internal/model"
)

// buildCSharpFile converts a tree-sitter CSharpResult into a model.CSharpFile.
func buildCSharpFile(r CSharpResult) *model.CSharpFile {
	base := filepath.Base(r.Path)
	isTest := strings.HasSuffix(base, "Test.cs") || strings.HasSuffix(base, "Tests.cs")

	return &model.CSharpFile{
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
