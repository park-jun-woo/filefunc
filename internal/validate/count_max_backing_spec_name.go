//ff:func feature=validate type=model control=sequence
//ff:what CountMaxBacking의 toulmin.Spec 이름 — rule 함수가 specs.Find로 찾는 키
package validate

// SpecName returns "CountMax", the name CountMax uses to find this spec in its Specs.
func (b *CountMaxBacking) SpecName() string { return "CountMax" }
