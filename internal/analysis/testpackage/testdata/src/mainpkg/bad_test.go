package main // want "bad_test.go can be a blackbox test and should use 'package main_test'"

import "testing"

func TestMainBad(t *testing.T) {}
