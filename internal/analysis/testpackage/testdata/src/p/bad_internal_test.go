package p_test // want "bad_internal_test.go uses 'package p_test' and should be renamed to bad_test.go"

import "testing"

func TestBadInternal(t *testing.T) {}
