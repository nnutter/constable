package main_test // want "bad_internal_test.go uses 'package main_test' and should be renamed to bad_test.go"

import "testing"

func TestMainBadInternal(t *testing.T) {}
