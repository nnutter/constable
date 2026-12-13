package bareinternal_test // want "internal_test.go uses 'package bareinternal_test' and should be renamed to bareinternal_test.go"

import "testing"

func TestBareInternal(t *testing.T) {}
