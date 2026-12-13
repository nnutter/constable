package p // want "whitebox tests should go in bad_unexported_internal_test.go and use 'package p'; blackbox tests should go in bad_unexported_test.go and use 'package p_test'"

import "testing"

func TestBadUnexported(t *testing.T) { secret() }
