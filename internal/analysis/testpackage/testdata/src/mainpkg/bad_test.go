package main // want "whitebox tests should go in bad_internal_test.go and use 'package main'; blackbox tests should go in bad_test.go and use 'package main_test'"

import "testing"

func TestMainBad(t *testing.T) {}
