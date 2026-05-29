//ff:func feature=parse type=parser control=iteration dimension=1
//ff:what 매치의 @v 캡처(변수명)만 골라 const 변수명 슬라이스에 추가
package parse

import (
	sitter "github.com/smacker/go-tree-sitter"
)

// appendConstVarName appends the text of the match's "v" capture (the const
// field's variable name) to names.
func appendConstVarName(names []string, match *sitter.QueryMatch, query *sitter.Query, src []byte) []string {
	for _, capture := range match.Captures {
		if query.CaptureNameForId(capture.Index) == "v" {
			names = append(names, capture.Node.Content(src))
		}
	}
	return names
}
