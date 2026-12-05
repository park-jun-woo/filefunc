//ff:func feature=validate type=util control=iteration dimension=1
//ff:what 금지된 제어 구조가 depth 1에 존재하는지 검사
package validate

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/filefunc/internal/model"
	"github.com/park-jun-woo/filefunc/internal/parse"
)

func checkForbiddenControl(sf model.SourceFile, b *ControlMatchBacking) (float64, any) {
	for _, f := range strings.Split(b.MustNotHave, "|") {
		if !hasForbidden(sf.GetPath(), f) {
			continue
		}
		msg := b.Message
		if strings.Contains(msg, "%s") {
			actual := parse.DetectControl(sf.GetPath())
			msg = fmt.Sprintf(b.Message, actual, actual)
		}
		return 1.0, []model.Violation{{
			File:    sf.GetPath(),
			Rule:    b.Rule,
			Level:   "ERROR",
			Message: msg,
		}}
	}
	return -1.0, nil
}
