//ff:func feature=validate type=model control=sequence
//ff:what ControlMatchBacking의 toulmin.Spec 이름 — rule 함수가 specs.Find로 찾는 키
package validate

// SpecName returns "ControlMatch", the name ControlMatch uses to find this spec in its Specs.
func (b *ControlMatchBacking) SpecName() string { return "ControlMatch" }
