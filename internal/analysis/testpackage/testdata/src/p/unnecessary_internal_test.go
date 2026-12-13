package p // want "unnecessary_internal_test.go does not need internal access; rename to unnecessary_test.go and use 'package p_test'"

import "testing"

func TestUnnecessary(t *testing.T) {}
