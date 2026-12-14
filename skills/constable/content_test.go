package constable_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/constable/skills/constable"
)

// wantIDs is every diagnostic code, in the sorted order that List returns.
var wantIDs = []string{
	"complexity/exceeds-limit",
	"errcheck/unchecked-error",
	"lean/unused-declaration",
	"methodical/method-placement",
	"nilaway/potential-nil-panic",
	"nonmutating/mutates-caller-state",
	"predicates/use-predicate-function",
	"pure/calls-clock",
	"pure/calls-os",
	"pure/calls-output",
	"pure/calls-random",
	"pure/mutates-caller-state",
	"pure/reads-ambient-value",
	"pure/spawns-goroutine",
	"pure/writes-global",
	"sumtype/missing-cases",
	"testify/use-assert",
	"testify/use-require",
	"testifylint/misuse",
	"testpackage/can-be-blackbox",
	"testpackage/internal-file-can-be-blackbox",
	"testpackage/internal-file-is-blackbox",
	"testpackage/package-mismatch",
	"unmodified/should-be-constant",
}

func TestList(t *testing.T) {
	codes := constable.List()

	ids := make([]string, 0, len(codes))
	for _, code := range codes {
		ids = append(ids, code.ID)
		assert.Equal(t, strings.TrimPrefix(code.ID, code.Analyzer+"/"), code.Name, code.ID)
		assert.NotEmpty(t, code.Summary, code.ID)
		assert.Contains(t, code.Guide, "# "+code.ID, code.ID)
		assert.Contains(t, code.Guide, code.Summary, code.ID)
	}
	assert.Equal(t, wantIDs, ids)
}

// TestEveryGuideStatesHowToReRunTheAnalyzer guards the validation step that
// each fragment gives: the analyzer's own flag, so one repair is checked
// without the other analyzers.
func TestEveryGuideStatesHowToReRunTheAnalyzer(t *testing.T) {
	for _, code := range constable.List() {
		assert.Contains(t, code.Guide, "constable -"+code.Analyzer+" ", code.ID)
	}
}

func TestListReturnsACopy(t *testing.T) {
	first := constable.List()
	require.NotEmpty(t, first)
	first[0].Summary = "changed"

	assert.NotEqual(t, "changed", constable.List()[0].Summary)
}

func TestLookup(t *testing.T) {
	t.Run("single code", func(t *testing.T) {
		codes, err := constable.Lookup([]string{"lean/unused-declaration"})
		require.NoError(t, err)
		require.Len(t, codes, 1)
		assert.Equal(t, "lean/unused-declaration", codes[0].ID)
		assert.Equal(t, "lean", codes[0].Analyzer)
	})

	t.Run("several codes in request order", func(t *testing.T) {
		codes, err := constable.Lookup([]string{"pure/calls-clock", "lean/unused-declaration"})
		require.NoError(t, err)
		assert.Equal(t, []string{"pure/calls-clock", "lean/unused-declaration"}, ids(codes))
	})

	t.Run("duplicate code", func(t *testing.T) {
		codes, err := constable.Lookup([]string{"pure/calls-clock", "pure/calls-clock"})
		require.NoError(t, err)
		assert.Equal(t, []string{"pure/calls-clock"}, ids(codes))
	})

	t.Run("analyzer name", func(t *testing.T) {
		codes, err := constable.Lookup([]string{"testify"})
		require.NoError(t, err)
		assert.Equal(t, []string{"testify/use-assert", "testify/use-require"}, ids(codes))
	})

	t.Run("analyzer name with a code that it already gave", func(t *testing.T) {
		codes, err := constable.Lookup([]string{"testify/use-require", "testify"})
		require.NoError(t, err)
		assert.Equal(t, []string{"testify/use-require", "testify/use-assert"}, ids(codes))
	})

	t.Run("unknown code", func(t *testing.T) {
		codes, err := constable.Lookup([]string{"lean/no-such-code"})
		require.Error(t, err)
		assert.Empty(t, codes)
		assert.Contains(t, err.Error(), `"lean/no-such-code"`)
	})

	t.Run("unknown code names every unknown name", func(t *testing.T) {
		codes, err := constable.Lookup([]string{"nope", "lean/unused-declaration", "also-nope"})
		require.Error(t, err)
		assert.Empty(t, codes, "an unknown name must not print the known codes")
		assert.Contains(t, err.Error(), `"nope"`)
		assert.Contains(t, err.Error(), `"also-nope"`)
		assert.NotContains(t, err.Error(), "lean")
	})

	t.Run("no names", func(t *testing.T) {
		codes, err := constable.Lookup(nil)
		require.NoError(t, err)
		assert.Empty(t, codes)
	})
}

func ids(codes []constable.Code) []string {
	ids := make([]string, len(codes))
	for i, code := range codes {
		ids[i] = code.ID
	}
	return ids
}

func TestCompose(t *testing.T) {
	tests := []struct {
		name     string
		analyzer string
		category string
		want     string
	}{
		{name: "own code", analyzer: "lean", category: "unused-declaration", want: "lean/unused-declaration"},
		{name: "testify assert", analyzer: "testify", category: "use-assert", want: "testify/use-assert"},
		{name: "empty category uses the default", analyzer: "nilaway", want: "nilaway/potential-nil-panic"},
		{name: "analyzer name uses the default", analyzer: "errcheck", category: "errcheck", want: "errcheck/unchecked-error"},
		{name: "sumtype", analyzer: "sumtype", want: "sumtype/missing-cases"},
		{name: "testifylint", analyzer: "testifylint", category: "testifylint", want: "testifylint/misuse"},
		{name: "unknown analyzer", analyzer: "other", want: "other"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, constable.Compose(test.analyzer, test.category))
		})
	}
}

func TestComposeEveryCode(t *testing.T) {
	for _, code := range constable.List() {
		assert.Equal(t, code.ID, constable.Compose(code.Analyzer, code.Name), code.ID)
	}
	assert.True(t, slices.IsSorted(wantIDs), "the fixture must stay sorted")
}
