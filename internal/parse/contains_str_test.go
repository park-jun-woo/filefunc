//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: containsStr — 문자열 슬라이스에 값이 있는지 확인하는 테스트 헬퍼
package parse

func containsStr(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
