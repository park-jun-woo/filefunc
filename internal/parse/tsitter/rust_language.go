//ff:func feature=parse type=parser control=sequence
//ff:what Rust tree-sitter 문법 핸들을 반환 (smacker 바인딩 캡슐화)
package tsitter

import (
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/rust"
)

// RustLanguage returns the Rust tree-sitter grammar handle.
func RustLanguage() *sitter.Language {
	return rust.GetLanguage()
}
