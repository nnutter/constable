package main // want "whitebox tests should go in bad_ref_internal_test.go and use 'package main'; blackbox tests should go in bad_ref_test.go and use 'package main_test'"

import "testing"

func TestMainBadRef(t *testing.T) { helper() }
