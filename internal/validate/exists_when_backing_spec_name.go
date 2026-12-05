//ff:func feature=validate type=model control=sequence
//ff:what ExistsWhenBacking의 toulmin.Spec 이름 — rule 함수가 specs.Find로 찾는 키
package validate

// SpecName returns "ExistsWhen", the name ExistsWhen uses to find this spec in its Specs.
func (b *ExistsWhenBacking) SpecName() string { return "ExistsWhen" }
