//ff:func feature=validate type=util control=iteration dimension=1
//ff:what C# 파일에서 금지된 제어 구조가 depth 1에 존재하는지 검사
package validate

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func checkForbiddenControlCSharp(cf *model.CSharpFile, b *ControlMatchBacking) (bool, any) {
	for _, kind := range strings.Split(b.MustNotHave, "|") {
		if !hasCSharpControl(cf, kind) {
			continue
		}
		msg := b.Message
		if strings.Contains(msg, "%s") {
			msg = fmt.Sprintf(b.Message, cf.Control, cf.Control)
		}
		return true, []model.Violation{{
			File:    cf.GetPath(),
			Rule:    b.Rule,
			Level:   "ERROR",
			Message: msg,
		}}
	}
	return false, nil
}
