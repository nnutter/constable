package fix // want "blackbox_test.go can be a blackbox test and should use 'package fix_test'"

import "testing"

func helper() int { return 1 }

func TestBlackbox(t *testing.T) {
	b := Box{Value: Answer() + Count + Limit + helper()}
	_ = b.Value
}
