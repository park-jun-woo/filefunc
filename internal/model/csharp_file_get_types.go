//ff:func feature=parse type=model control=sequence
//ff:what CSharpFile의 타입 목록(Classes + Interfaces 합산)을 반환하는 SourceFile 구현 메서드
package model

// GetTypes returns the combined list of class/struct/record/enum and interface names.
func (cf *CSharpFile) GetTypes() []string {
	result := make([]string, 0, len(cf.Classes)+len(cf.Interfaces))
	result = append(result, cf.Classes...)
	result = append(result, cf.Interfaces...)
	return result
}
