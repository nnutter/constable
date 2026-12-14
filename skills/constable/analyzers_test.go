package constable_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/nnutter/constable/internal/analysis/complexity"
	"github.com/nnutter/constable/internal/analysis/errcheck"
	"github.com/nnutter/constable/internal/analysis/lean"
	"github.com/nnutter/constable/internal/analysis/methodical"
	"github.com/nnutter/constable/internal/analysis/nilaway"
	"github.com/nnutter/constable/internal/analysis/nonmutating"
	"github.com/nnutter/constable/internal/analysis/predicates"
	"github.com/nnutter/constable/internal/analysis/pure"
	"github.com/nnutter/constable/internal/analysis/sumtype"
	"github.com/nnutter/constable/internal/analysis/testify"
	"github.com/nnutter/constable/internal/analysis/testifylint"
	"github.com/nnutter/constable/internal/analysis/testpackage"
	"github.com/nnutter/constable/internal/analysis/unmodified"
	"github.com/nnutter/constable/skills/constable"
)

// fixture is an analyzer with the testdata packages of its own tests, so this
// test sees the same diagnostics that those tests expect.
type fixture struct {
	analyzer *analysis.Analyzer
	patterns []string
	flags    map[string]string
}

func fixtures() []fixture {
	return []fixture{
		{analyzer: nonmutating.Analyzer, patterns: []string{"a"}},
		{analyzer: pure.Analyzer, patterns: []string{"p"}},
		{analyzer: lean.Analyzer, patterns: []string{"l"}},
		{analyzer: methodical.Analyzer, patterns: []string{"m", "generic", "imports"}},
		{analyzer: unmodified.Analyzer, patterns: []string{"u"}},
		{analyzer: predicates.Analyzer, patterns: []string{"p"}},
		{analyzer: complexity.Analyzer, patterns: []string{"d"}, flags: map[string]string{"limit": "2"}},
		{analyzer: testify.Analyzer, patterns: []string{"t"}},
		{analyzer: testpackage.Analyzer, patterns: []string{"p", "bareinternal", "mainpkg"}},
		{analyzer: errcheck.Analyzer, patterns: []string{"er"}},
		{analyzer: sumtype.Analyzer, patterns: []string{"st"}},
		{analyzer: testifylint.Analyzer, patterns: []string{"t"}},
		{analyzer: nilaway.Analyzer, patterns: []string{"na"}},
	}
}

// TestEveryCodeIsReported guards the registry against drift: a code that no
// analyzer reports is dead guidance, and a code that an analyzer reports but
// the registry lacks cannot be explained.
func TestEveryCodeIsReported(t *testing.T) {
	reported := make(map[string]bool)
	for _, f := range fixtures() {
		for _, id := range reportedIDs(t, f) {
			reported[id] = true
		}
	}

	for id := range reported {
		_, err := constable.Lookup([]string{id})
		require.NoError(t, err, "a diagnostic reports a code that the registry does not hold: %s", id)
	}
	for _, code := range constable.List() {
		assert.True(t, reported[code.ID], "no diagnostic reports the code: %s", code.ID)
	}
}

// reportedIDs runs one analyzer over its fixture packages and returns the
// composed identifier of every diagnostic that it reports.
func reportedIDs(t *testing.T, f fixture) []string {
	t.Helper()

	restoreFlags(t, f)
	pkgs := loadFixture(t, f)
	graph, err := checker.Analyze([]*analysis.Analyzer{f.analyzer}, pkgs, nil)
	require.NoError(t, err)

	var ids []string
	for act := range graph.All() {
		require.NoError(t, act.Err)
		if !act.IsRoot {
			continue
		}
		for _, diag := range act.Diagnostics {
			ids = append(ids, constable.Compose(act.Analyzer.Name, diag.Category))
		}
	}
	require.NotEmpty(t, ids, "the fixture must make %s report a diagnostic", f.analyzer.Name)
	return ids
}

func restoreFlags(t *testing.T, f fixture) {
	t.Helper()

	for name, value := range f.flags {
		previous := f.analyzer.Flags.Lookup(name).Value.String()
		require.NoError(t, f.analyzer.Flags.Set(name, value))
		t.Cleanup(func() {
			require.NoError(t, f.analyzer.Flags.Set(name, previous))
		})
	}
}

// loadFixture loads the packages in the analyzer's own testdata folder, in the
// GOPATH mode that analysistest uses for them.
func loadFixture(t *testing.T, f fixture) []*packages.Package {
	t.Helper()

	dir := testdataDir(t, f.analyzer.Name)
	env := append(os.Environ(), "GO111MODULE=off", "GOPATH="+dir)
	pkgs, err := packages.Load(&packages.Config{
		Mode:  packages.LoadAllSyntax,
		Dir:   dir,
		Env:   env,
		Tests: true,
	}, f.patterns...)
	require.NoError(t, err)
	require.NotEmpty(t, pkgs)
	require.Zero(t, packages.PrintErrors(pkgs))
	return pkgs
}

// testdataDir returns the testdata folder of an analyzer package, whose
// packages the analyzer's own tests already exercise.
func testdataDir(t *testing.T, analyzer string) string {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	return filepath.Join(root, "internal", "analysis", analyzer, "testdata")
}
