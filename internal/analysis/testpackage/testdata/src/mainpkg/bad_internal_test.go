package main_test // want "whitebox tests should go in bad_internal_test.go and use 'package main'; blackbox tests should go in bad_test.go and use 'package main_test'"

import "testing"

func TestMainBadInternal(t *testing.T) {}
