//ff:func feature=parse type=parser control=sequence
//ff:what Java tree-sitter 문법 핸들을 반환 (smacker 바인딩 캡슐화)
package tsitter

import (
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/java"
)

// JavaLanguage returns the Java tree-sitter grammar handle.
func JavaLanguage() *sitter.Language {
	return java.GetLanguage()
}
