//ff:func feature=parse type=parser control=sequence
//ff:what C# tree-sitter 문법 핸들을 반환 (smacker 바인딩 캡슐화)
package tsitter

import (
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/csharp"
)

// CSharpLanguage returns the C# tree-sitter grammar handle.
func CSharpLanguage() *sitter.Language {
	return csharp.GetLanguage()
}
