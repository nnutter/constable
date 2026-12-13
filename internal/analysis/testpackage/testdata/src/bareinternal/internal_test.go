package bareinternal_test // want "whitebox tests should go in internal_test.go and use 'package bareinternal'; blackbox tests should go in bareinternal_test.go and use 'package bareinternal_test'"

import "testing"

func TestBareInternal(t *testing.T) {}
