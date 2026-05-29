//ff:func feature=parse type=model control=sequence
//ff:what JavaFile의 메서드 목록(생성자 포함)을 반환하는 SourceFile 구현 메서드
package model

// GetMethods returns the list of method and constructor names.
func (jf *JavaFile) GetMethods() []string {
	result := make([]string, 0, len(jf.Methods)+len(jf.Constructors))
	result = append(result, jf.Methods...)
	result = append(result, jf.Constructors...)
	return result
}
