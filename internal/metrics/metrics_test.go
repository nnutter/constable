package metrics_test

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/nnutter/constable/internal/metrics"
)

func TestResolvePath(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "alice")
	xdg := filepath.Join(string(filepath.Separator), "var", "state")
	custom := filepath.Join(string(filepath.Separator), "tmp", "custom.jsonl")

	type testCase struct {
		name      string
		noMetrics bool
		env       map[string]string
		homeDir   string
		homeErr   error
		want      string
	}

	cases := []testCase{
		{
			name:    "default home fallback",
			homeDir: home,
			want:    filepath.Join(home, ".local", "state", "analysis-metrics", "events.jsonl"),
		},
		{
			name:    "xdg state home",
			env:     map[string]string{"XDG_STATE_HOME": xdg},
			homeDir: home,
			want:    filepath.Join(xdg, "analysis-metrics", "events.jsonl"),
		},
		{
			name:    "explicit path overrides xdg",
			env:     map[string]string{"XDG_STATE_HOME": xdg, metrics.EnvPath: custom},
			homeDir: home,
			want:    custom,
		},
		{
			name:      "no-metrics flag disables even with explicit path",
			noMetrics: true,
			env:       map[string]string{metrics.EnvPath: custom},
			homeDir:   home,
			want:      "",
		},
		{
			name:    "disable env var 1",
			env:     map[string]string{metrics.EnvDisable: "1", metrics.EnvPath: custom},
			homeDir: home,
			want:    "",
		},
		{
			name:    "disable env var true",
			env:     map[string]string{metrics.EnvDisable: "true"},
			homeDir: home,
			want:    "",
		},
		{
			name:    "disable env var false keeps enabled",
			env:     map[string]string{metrics.EnvDisable: "FALSE", metrics.EnvPath: custom},
			homeDir: home,
			want:    custom,
		},
		{
			name:    "disable env var 0 keeps enabled",
			env:     map[string]string{metrics.EnvDisable: "0", metrics.EnvPath: custom},
			homeDir: home,
			want:    custom,
		},
		{
			name:    "home dir error returns empty",
			homeErr: errors.New("no home"),
			want:    "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := metrics.ResolvePath(
				tc.noMetrics,
				func(key string) string { return tc.env[key] },
				func() (string, error) { return tc.homeDir, tc.homeErr },
			)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDetectContext(t *testing.T) {
	type testCase struct {
		name string
		env  map[string]string
		want string
	}

	cases := []testCase{
		{
			name: "explicit context wins",
			env:  map[string]string{metrics.EnvContext: "agent", "CI": "true", "GIT_INDEX_FILE": "/tmp/idx"},
			want: "agent",
		},
		{
			name: "ci env var",
			env:  map[string]string{"CI": "true"},
			want: "ci",
		},
		{
			name: "github actions env var",
			env:  map[string]string{"GITHUB_ACTIONS": "true"},
			want: "ci",
		},
		{
			name: "git hook index file",
			env:  map[string]string{"GIT_INDEX_FILE": "/repo/.git/index"},
			want: "hook",
		},
		{
			name: "manual fallback",
			env:  map[string]string{},
			want: "manual",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := metrics.DetectContext(func(key string) string { return tc.env[key] })
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRepoFromPackages(t *testing.T) {
	cwd := filepath.Join(string(filepath.Separator), "work", "myrepo")

	t.Run("main module path", func(t *testing.T) {
		roots := []*packages.Package{
			{Module: &packages.Module{Path: "github.com/example/app", Main: true}},
			{Module: &packages.Module{Path: "github.com/example/dep", Main: false}},
		}
		assert.Equal(t, "github.com/example/app", metrics.RepoFromPackages(roots, cwd))
	})

	t.Run("multiple main modules sorted", func(t *testing.T) {
		roots := []*packages.Package{
			{Module: &packages.Module{Path: "github.com/example/b", Main: true}},
			{Module: &packages.Module{Path: "github.com/example/a", Main: true}},
			{Module: &packages.Module{Path: "github.com/example/a", Main: true}},
		}
		assert.Equal(t, "github.com/example/a,github.com/example/b", metrics.RepoFromPackages(roots, cwd))
	})

	t.Run("fallback to cwd base", func(t *testing.T) {
		roots := []*packages.Package{nil, {Module: nil}, {Module: &packages.Module{Path: "dep", Main: false}}}
		assert.Equal(t, "myrepo", metrics.RepoFromPackages(roots, cwd))
	})
}

func TestAppend(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "analysis-metrics", "events.jsonl")

	first := metrics.RunEvent{
		Timestamp: time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC),
		Tool:      "constable",
		Version:   "v1.0.0",
		Repo:      "github.com/example/repo",
		Context:   "hook",
		Mode:      "check",
		ExitCode:  0,
		Packages:  3,
	}
	second := metrics.RunEvent{
		Timestamp: time.Date(2026, 12, 10, 18, 1, 0, 0, time.UTC),
		Tool:      "constable",
		Version:   "v1.0.0",
		Repo:      "github.com/example/repo",
		Context:   "manual",
		Mode:      "fix",
		ExitCode:  3,
		FixPasses: 2,
		Analyzers: map[string]metrics.AnalyzerStats{
			"lean": {DurationMs: 12, Diagnostics: 1, Fixed: 2},
		},
	}

	require.NoError(t, metrics.Append(path, first))
	require.NoError(t, metrics.Append(path, second))

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	require.Len(t, lines, 2)

	var decodedFirst, decodedSecond metrics.RunEvent
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &decodedFirst))
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &decodedSecond))

	assert.Equal(t, metrics.SchemaVersion, decodedFirst.SchemaVersion)
	assert.Equal(t, "hook", decodedFirst.Context)
	assert.NotNil(t, decodedFirst.Analyzers)

	assert.Equal(t, metrics.SchemaVersion, decodedSecond.SchemaVersion)
	assert.Equal(t, 2, decodedSecond.FixPasses)
	assert.Equal(t, metrics.AnalyzerStats{DurationMs: 12, Diagnostics: 1, Fixed: 2}, decodedSecond.Analyzers["lean"])
}

func TestCollectGraph(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/sample\n\ngo 1.26\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.go"), []byte("package sample\n\nfunc F() {}\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a_test.go"), []byte("package sample\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n"), 0o600))

	exclusiveDep := &analysis.Analyzer{
		Name: "exclusive_dep",
		Doc:  "exclusive helper",
		Run: func(pass *analysis.Pass) (any, error) {
			time.Sleep(5 * time.Millisecond)
			return nil, nil
		},
	}
	sharedDep := &analysis.Analyzer{
		Name: "shared_dep",
		Doc:  "shared helper",
		Run: func(pass *analysis.Pass) (any, error) {
			time.Sleep(5 * time.Millisecond)
			return nil, nil
		},
	}
	reporter := &analysis.Analyzer{
		Name:     "reporter",
		Doc:      "reports one fixable diagnostic on a.go",
		Requires: []*analysis.Analyzer{exclusiveDep, sharedDep},
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				if filepath.Base(pass.Fset.File(f.Pos()).Name()) != "a.go" {
					continue
				}
				pass.Report(analysis.Diagnostic{
					Pos:     f.Name.Pos(),
					End:     f.Name.End(),
					Message: "sample issue",
					SuggestedFixes: []analysis.SuggestedFix{
						{Message: "fix sample"},
					},
				})
			}
			return nil, nil
		},
	}
	clean := &analysis.Analyzer{
		Name:     "clean",
		Doc:      "reports nothing",
		Requires: []*analysis.Analyzer{sharedDep},
		Run: func(pass *analysis.Pass) (any, error) {
			return nil, nil
		},
	}

	cfg := &packages.Config{
		Dir:   dir,
		Mode:  packages.LoadSyntax | packages.NeedModule,
		Tests: true,
	}
	initial, err := packages.Load(cfg, "./...")
	require.NoError(t, err)
	require.Empty(t, packages.PrintErrors(initial))

	analyzers := []*analysis.Analyzer{reporter, clean}
	graph, err := checker.Analyze(analyzers, initial, &checker.Options{})
	require.NoError(t, err)

	stats := metrics.CollectGraph(graph, analyzers)
	require.Contains(t, stats, "reporter")
	require.Contains(t, stats, "clean")

	// Plain and test-variant packages both analyze a.go, so deduplication
	// should report 1 diagnostic rather than 2.
	assert.Equal(t, 1, stats["reporter"].Diagnostics)
	assert.Equal(t, 1, stats["reporter"].SuggestedFixes)
	assert.Equal(t, 0, stats["reporter"].Errors)
	// Exclusive dependency slept >= 5ms per package variant, so duration_ms > 0.
	assert.GreaterOrEqual(t, stats["reporter"].DurationMs, int64(5))

	assert.Equal(t, 0, stats["clean"].Diagnostics)
	assert.Equal(t, 0, stats["clean"].SuggestedFixes)

	fixed := metrics.CountFixedDiagnostics(graph)
	assert.Equal(t, map[string]int{"reporter": 1}, fixed)

	merged := metrics.MergePassStats(
		map[string]metrics.AnalyzerStats{"reporter": {DurationMs: 10, Diagnostics: 3}},
		stats,
	)
	metrics.ApplyFixedCounts(merged, fixed)
	assert.Equal(t, 10+stats["reporter"].DurationMs, merged["reporter"].DurationMs)
	assert.Equal(t, 1, merged["reporter"].Diagnostics)
	assert.Equal(t, 1, merged["reporter"].Fixed)
}
