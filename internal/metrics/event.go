// Package metrics records local JSONL run metrics for static analysis tools.
package metrics

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SchemaVersion identifies the JSONL event schema emitted by this package.
const SchemaVersion = 1

// RunEvent is one JSONL record summarizing a single analysis invocation.
type RunEvent struct {
	SchemaVersion     int                      `json:"schema_version"`
	Timestamp         time.Time                `json:"ts"`
	Tool              string                   `json:"tool"`
	Version           string                   `json:"version"`
	Repo              string                   `json:"repo"`
	Context           string                   `json:"context"`
	Mode              string                   `json:"mode"`
	ExitCode          int                      `json:"exit_code"`
	DurationMs        int64                    `json:"duration_ms"`
	LoadDurationMs    int64                    `json:"load_duration_ms"`
	AnalyzeDurationMs int64                    `json:"analyze_duration_ms"`
	Packages          int                      `json:"packages"`
	FixPasses         int                      `json:"fix_passes"`
	FilesFixed        int                      `json:"files_fixed"`
	Analyzers         map[string]AnalyzerStats `json:"analyzers"`
}

// AnalyzerStats holds per-analyzer counts and runtime for one invocation.
type AnalyzerStats struct {
	DurationMs     int64 `json:"duration_ms"`
	Diagnostics    int   `json:"diagnostics"`
	SuggestedFixes int   `json:"suggested_fixes"`
	Fixed          int   `json:"fixed"`
	Errors         int   `json:"errors"`
}

// Append writes event as a single JSON line to path, creating parent
// directories as needed.
func Append(path string, event RunEvent) error {
	if event.SchemaVersion == 0 {
		event.SchemaVersion = SchemaVersion
	}
	if event.Analyzers == nil {
		event.Analyzers = make(map[string]AnalyzerStats)
	}
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal metrics event: %w", err)
	}
	line := append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create metrics directory %s: %w", dir, err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) // #nosec G304 -- Metrics path is explicitly configured by the user or XDG state home.
	if err != nil {
		return fmt.Errorf("open metrics file %s: %w", path, err)
	}
	_, writeErr := file.Write(line)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write metrics file %s: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close metrics file %s: %w", path, closeErr)
	}
	return nil
}
