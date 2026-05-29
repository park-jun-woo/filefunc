//ff:func feature=parse type=parser control=sequence
//ff:what RustResult 추출 결과를 model.RustFile로 변환
package parse

import (
	"github.com/park-jun-woo/filefunc/internal/model"
)

// buildRustFile converts a tree-sitter RustResult into a model.RustFile.
func buildRustFile(r RustResult) *model.RustFile {
	return &model.RustFile{
		Path:              r.Path,
		Module:            r.Module,
		Funcs:             r.Funcs,
		Types:             r.Types,
		Methods:           r.Methods,
		Vars:              r.Vars,
		Lines:             r.Lines,
		MaxDepth:          r.MaxDepth,
		IsTest:            r.IsTest,
		Control:           r.Control,
		HasLoopAtDepth1:   r.HasLoopAtDepth1,
		HasSwitchAtDepth1: r.HasSwitchAtDepth1,
		FuncLines:         r.FuncLines,
		Calls:             r.Calls,
		BodyHash:          r.BodyHash,
	}
}
