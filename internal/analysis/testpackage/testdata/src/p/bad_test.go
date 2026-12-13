package p // want "bad_test.go can be a blackbox test and should use 'package p_test'"

import "testing"

func TestBad(t *testing.T) {}
