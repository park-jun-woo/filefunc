//ff:func feature=validate type=util control=selection
//ff:what A10 통과 테스트: selection이고 switch 존재
package testdata

// SelectionWithSwitch is a test func that satisfies A10.
func SelectionWithSwitch(kind string) int {
	switch kind {
	case "a":
		return 1
	default:
		return 0
	}
}
