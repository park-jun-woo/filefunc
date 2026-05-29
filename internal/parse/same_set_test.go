//ff:func feature=parse type=util control=iteration dimension=1
//ff:what test: sameSet — 두 문자열 슬라이스가 같은 집합인지 비교하는 테스트 헬퍼
package parse

func sameSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for _, w := range want {
		if !containsStr(got, w) {
			return false
		}
	}
	return true
}
