//ff:func feature=validate type=util control=sequence
//ff:what rule 입력 ground를 맥락 키 ground에 묶는 toulmin.InSpec 반환
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// groundInput binds the rule input "ground" to the context key "ground",
// where evaluateFile stores the file's *ValidateGround.
func groundInput() toulmin.InSpec {
	return toulmin.InSpec{Name: "ground", Path: []string{"ground"}}
}
