//ff:func feature=validate type=util control=sequence
//ff:what test: holds — rule 판정값 (float64, any)를 (verdict > 0, evidence)로 바꾼다
package validate

func holds(v float64, ev any) (ok bool, evidence any) {
	return v > 0, ev
}
