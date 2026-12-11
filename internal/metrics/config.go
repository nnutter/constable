package metrics

import (
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	// EnvPath overrides the default metrics JSONL file path.
	EnvPath = "ANALYSIS_METRICS_PATH"

	// EnvDisable disables metrics collection when set to a truthy value.
	EnvDisable = "ANALYSIS_METRICS_DISABLE"

	// EnvContext overrides automatic invocation context detection.
	EnvContext = "ANALYSIS_CONTEXT"

	defaultDirName  = "analysis-metrics"
	defaultFileName = "events.jsonl"
)

// ResolvePath returns the JSONL file path to append metrics to, or "" when
// metrics are disabled.
func ResolvePath(noMetrics bool, getenv func(string) string, userHomeDir func() (string, error)) string {
	if noMetrics || isDisabled(getenv(EnvDisable)) {
		return ""
	}
	if path := strings.TrimSpace(getenv(EnvPath)); path != "" {
		return path
	}
	if stateHome := strings.TrimSpace(getenv("XDG_STATE_HOME")); stateHome != "" {
		return filepath.Join(stateHome, defaultDirName, defaultFileName)
	}
	home, err := userHomeDir()
	if err != nil || isEmptyString(strings.TrimSpace(home)) {
		return ""
	}
	return filepath.Join(home, ".local", "state", defaultDirName, defaultFileName)
}

func isDisabled(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "0", "false":
		return false
	default:
		return true
	}
}

func isEmptyString(s string) bool {
	return s == ""
}

// DetectContext returns the invocation context from ANALYSIS_CONTEXT or
// falls back to environment-based detection ("ci", "hook", or "manual").
func DetectContext(getenv func(string) string) string {
	if explicit := strings.TrimSpace(getenv(EnvContext)); explicit != "" {
		return explicit
	}
	if isSet(getenv("CI")) || isSet(getenv("GITHUB_ACTIONS")) {
		return "ci"
	}
	if isSet(getenv("GIT_INDEX_FILE")) {
		return "hook"
	}
	return "manual"
}

func isSet(s string) bool {
	return strings.TrimSpace(s) != ""
}

// RepoFromPackages returns the main module path of the loaded packages,
// falling back to the base name of cwd when no main module is present.
func RepoFromPackages(roots []*packages.Package, cwd string) string {
	var modules []string
	seen := make(map[string]bool)
	for _, root := range roots {
		if hasMainModule(root) && isUnseen(seen, root.Module.Path) {
			seen[root.Module.Path] = true
			modules = append(modules, root.Module.Path)
		}
	}
	if len(modules) > 0 {
		slices.Sort(modules)
		return strings.Join(modules, ",")
	}
	return filepath.Base(cwd)
}

func hasMainModule(root *packages.Package) bool {
	if root == nil {
		return false
	}
	if root.Module == nil {
		return false
	}
	if !root.Module.Main {
		return false
	}
	return root.Module.Path != ""
}

func isUnseen(seen map[string]bool, key string) bool {
	return !seen[key]
}
