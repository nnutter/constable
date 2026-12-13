package fix // want "no_refs_test.go can be a blackbox test and should use 'package fix_test'"

import "testing"

func TestNoRefs(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
}
