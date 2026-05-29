//ff:func feature=parse type=parser control=sequence
//ff:what func signature+body 텍스트의 SHA-256 앞 8자리 해시 계산 (parse·llmc 공용)
package tsitter

import (
	"crypto/sha256"
	"fmt"

	sitter "github.com/smacker/go-tree-sitter"
)

// BodyHash returns the SHA-256 hash (first 8 hex chars) of a function node's
// full source text (signature + body). Both the parse and llmc paths call this
// single function with the same node text, so their hashes always agree.
func BodyHash(node *sitter.Node, src []byte) string {
	text := node.Content(src)
	h := sha256.Sum256([]byte(text))
	return fmt.Sprintf("%x", h[:4])
}
