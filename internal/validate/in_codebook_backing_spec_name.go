//ff:func feature=validate type=model control=sequence
//ff:what InCodebookBacking의 toulmin.Spec 이름 — rule 함수가 specs.Find로 찾는 키
package validate

// SpecName returns "InCodebook", the name InCodebook uses to find this spec in its Specs.
func (b *InCodebookBacking) SpecName() string { return "InCodebook" }
