//ff:func feature=parse type=model control=sequence
//ff:what JavaFile의 상수 필드 목록을 반환하는 SourceFile 구현 메서드
package model

// GetVars returns the list of constant field names.
func (jf *JavaFile) GetVars() []string { return jf.Vars }
