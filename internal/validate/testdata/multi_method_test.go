package testdata

import "testing"

func TestStart(t *testing.T) {
	s := &Server{}
	s.Start()
}

func TestStop(t *testing.T) {
	s := &Server{}
	s.Stop()
}
