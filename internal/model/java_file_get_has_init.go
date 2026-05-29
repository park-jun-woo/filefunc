//ff:func feature=parse type=model control=sequence
//ff:what JavaFile의 init 함수 유무를 반환하는 SourceFile 구현 메서드 (Java는 항상 false)
package model

// GetHasInit returns false — Java has no Go-style init().
func (jf *JavaFile) GetHasInit() bool { return false }
