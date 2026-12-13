package p_test // want "whitebox tests should go in bad_internal_test.go and use 'package p'; blackbox tests should go in bad_test.go and use 'package p_test'"

import "testing"

func TestBadInternal(t *testing.T) {}
