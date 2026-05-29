//ff:func feature=parse type=parser control=sequence
//ff:what 소스 바이트와 언어를 받아 tree-sitter 구문 트리로 파싱
package tsitter

import (
	"context"

	sitter "github.com/smacker/go-tree-sitter"
)

// ParseSource parses source bytes with the given tree-sitter grammar and
// returns the resulting syntax tree.
func ParseSource(src []byte, lang *sitter.Language) (*sitter.Tree, error) {
	parser := sitter.NewParser()
	parser.SetLanguage(lang)
	return parser.ParseCtx(context.Background(), nil, src)
}
