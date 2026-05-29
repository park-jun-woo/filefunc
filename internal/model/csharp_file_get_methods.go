//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 메서드 목록(생성자 포함, 접근자 제외)을 반환하는 SourceFile 구현 메서드
package model

// GetMethods returns the list of method and constructor names (accessors excluded).
func (cf *CSharpFile) GetMethods() []string {
	result := make([]string, 0, len(cf.Methods)+len(cf.Constructors))
	result = append(result, cf.Methods...)
	result = append(result, cf.Constructors...)
	return result
}
