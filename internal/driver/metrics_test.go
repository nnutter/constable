package driver_test

import (
	"bytes"
	"encoding/json/v2"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"

	"github.com/nnutter/constable/internal/analysis/lean"
	"github.com/nnutter/constable/internal/analysis/unmodified"
	"github.com/nnutter/constable/internal/driver"
	"github.com/nnutter/constable/internal/metrics"
)

func TestRunRecordsMetricsCheckMode(t *testing.T) {
	dir := writeDriverMetricsModule(t, "package sample\n\nvar answer = 42\n\nfunc Use() int { return answer }\n")
	t.Chdir(dir)

	metricsPath := filepath.Join(t.TempDir(), "events.jsonl")
	code := driver.Run(
		[]string{"./..."},
		[]*analysis.Analyzer{lean.Analyzer, unmodified.Analyzer},
		driver.Options{
			IncludeTests:   true,
			Context:        -1,
			Tool:           "constable",
			Version:        "v1.2.3",
			MetricsPath:    metricsPath,
			MetricsContext: "agent",
		},
	)
	assert.Equal(t, 3, code)

	events := readMetricsEvents(t, metricsPath)
	require.Len(t, events, 1)
	ev := events[0]
	assert.Equal(t, metrics.SchemaVersion, ev.SchemaVersion)
	assert.Equal(t, "constable", ev.Tool)
	assert.Equal(t, "v1.2.3", ev.Version)
	assert.Equal(t, "example.com/sample", ev.Repo)
	assert.Equal(t, "agent", ev.Context)
	assert.Equal(t, "check", ev.Mode)
	assert.Equal(t, 3, ev.ExitCode)
	assert.Equal(t, 1, ev.Packages)
	assert.Equal(t, 0, ev.FixPasses)
	assert.Equal(t, 0, ev.FilesFixed)
	assert.Equal(t, 0, ev.Analyzers["lean"].Diagnostics)
	assert.Equal(t, 1, ev.Analyzers["unmodified"].Diagnostics)
	assert.Equal(t, 1, ev.Analyzers["unmodified"].SuggestedFixes)
	assert.Equal(t, 0, ev.Analyzers["unmodified"].Fixed)
}

func TestRunRecordsMetricsFixMode(t *testing.T) {
	dir := writeDriverMetricsModule(t, "package sample\n\nvar answer = 42\n\nfunc Use() int { return answer }\n")
	t.Chdir(dir)

	metricsPath := filepath.Join(t.TempDir(), "events.jsonl")
	code := driver.Run(
		[]string{"./..."},
		[]*analysis.Analyzer{unmodified.Analyzer},
		driver.Options{
			Fix:            true,
			IncludeTests:   true,
			Context:        -1,
			Tool:           "constable",
			Version:        "v1.2.3",
			MetricsPath:    metricsPath,
			MetricsContext: "manual",
		},
	)
	assert.Equal(t, 0, code)

	events := readMetricsEvents(t, metricsPath)
	require.Len(t, events, 1)
	ev := events[0]
	assert.Equal(t, "fix", ev.Mode)
	assert.Equal(t, 0, ev.ExitCode)
	assert.Equal(t, 2, ev.FixPasses)
	assert.Equal(t, 1, ev.FilesFixed)
	assert.Equal(t, 0, ev.Analyzers["unmodified"].Diagnostics)
	assert.Equal(t, 1, ev.Analyzers["unmodified"].Fixed)
}

func TestRunRecordsMetricsFixDiffMode(t *testing.T) {
	dir := writeDriverMetricsModule(t, "package sample\n\nvar answer = 42\n\nfunc Use() int { return answer }\n")
	t.Chdir(dir)

	metricsPath := filepath.Join(t.TempDir(), "events.jsonl")
	code := driver.Run(
		[]string{"./..."},
		[]*analysis.Analyzer{unmodified.Analyzer},
		driver.Options{
			Fix:          true,
			Diff:         true,
			IncludeTests: true,
			Context:      -1,
			MetricsPath:  metricsPath,
		},
	)
	assert.Equal(t, 0, code)

	events := readMetricsEvents(t, metricsPath)
	require.Len(t, events, 1)
	ev := events[0]
	assert.Equal(t, "fix-diff", ev.Mode)
	assert.Equal(t, 0, ev.FilesFixed)
	assert.Equal(t, 0, ev.Analyzers["unmodified"].Fixed)
}

func TestRunMetricsWriteErrorDoesNotAffectExitCode(t *testing.T) {
	dir := writeDriverMetricsModule(t, "package sample\n\nconst answer = 42\n\nfunc Use() int { return answer }\n")
	t.Chdir(dir)

	// Point MetricsPath at a directory so opening it as a file fails.
	badPath := t.TempDir()

	var logBuf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logBuf)
	t.Cleanup(func() { log.SetOutput(origOut) })

	code := driver.Run(
		[]string{"./..."},
		[]*analysis.Analyzer{unmodified.Analyzer},
		driver.Options{
			IncludeTests: true,
			Context:      -1,
			MetricsPath:  badPath,
		},
	)
	assert.Equal(t, 0, code)
	assert.Contains(t, logBuf.String(), "warning: analysis metrics not recorded")
}

func writeDriverMetricsModule(t *testing.T, source string) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/sample\n\ngo 1.26\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.go"), []byte(source), 0o600))
	return dir
}

func readMetricsEvents(t *testing.T, path string) []metrics.RunEvent {
	t.Helper()

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	events := make([]metrics.RunEvent, 0, len(lines))
	for _, line := range lines {
		var ev metrics.RunEvent
		require.NoError(t, json.Unmarshal([]byte(line), &ev))
		events = append(events, ev)
	}
	return events
}
