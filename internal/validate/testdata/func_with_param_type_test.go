package testdata

import "testing"

func TestCheckWithParam(t *testing.T) {
	CheckWithParam(checkInput{name: "x"})
}
