package constable_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nnutter/constable/internal/codes"
	"github.com/nnutter/constable/skills/constable"
)

// TestCodeSetMatchesTheRegistry guards the closed set of codes against drift.
// A variant without a fragment cannot explain itself, and a fragment without a
// variant cannot be reported.
func TestCodeSetMatchesTheRegistry(t *testing.T) {
	var declared []string
	for _, code := range codes.All() {
		declared = append(declared, codes.Name(code))
	}

	var published []string
	for _, code := range constable.List() {
		published = append(published, code.Name)
	}

	slices.Sort(declared)
	slices.Sort(published)
	assert.Equal(t, published, declared)
}
