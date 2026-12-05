//ff:func feature=validate type=util control=iteration dimension=1
//ff:what Java 파일에서 금지된 제어 구조가 depth 1에 존재하는지 검사
package validate

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/filefunc/internal/model"
)

func checkForbiddenControlJava(jf *model.JavaFile, b *ControlMatchBacking) (float64, any) {
	for _, kind := range strings.Split(b.MustNotHave, "|") {
		if !hasJavaControl(jf, kind) {
			continue
		}
		msg := b.Message
		if strings.Contains(msg, "%s") {
			msg = fmt.Sprintf(b.Message, jf.Control, jf.Control)
		}
		return 1.0, []model.Violation{{
			File:    jf.GetPath(),
			Rule:    b.Rule,
			Level:   "ERROR",
			Message: msg,
		}}
	}
	return -1.0, nil
}
