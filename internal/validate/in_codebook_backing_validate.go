//ff:func feature=validate type=model control=sequence
//ff:what InCodebookBacking의 toulmin.Spec 검증 — 선언 시점 검사 항목 없음
package validate

// Validate implements toulmin.Spec. The backing has no field constraints to check.
func (b *InCodebookBacking) Validate() error { return nil }
