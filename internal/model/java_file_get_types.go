//ff:func feature=parse type=model control=sequence
//ff:what JavaFile의 타입 목록(Classes + Interfaces 합산)을 반환하는 SourceFile 구현 메서드
package model

// GetTypes returns the combined list of class/enum/record and interface names.
func (jf *JavaFile) GetTypes() []string {
	result := make([]string, 0, len(jf.Classes)+len(jf.Interfaces))
	result = append(result, jf.Classes...)
	result = append(result, jf.Interfaces...)
	return result
}
