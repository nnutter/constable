package metrics

import (
	"go/token"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
)

type diagKey struct {
	pos      token.Position
	end      token.Position
	message  string
	analyzer string
}

// CollectGraph extracts per-analyzer stats from graph for the enabled
// top-level analyzers.
func CollectGraph(graph *checker.Graph, analyzers []*analysis.Analyzer) map[string]AnalyzerStats {
	stats := make(map[string]AnalyzerStats, len(analyzers))
	for _, a := range analyzers {
		stats[a.Name] = AnalyzerStats{}
	}
	if graph == nil {
		return stats
	}

	durations := collectDurations(graph)
	for name, dur := range durations {
		entry := stats[name]
		entry.DurationMs = dur.Milliseconds()
		stats[name] = entry
	}

	collectDiagnostics(graph, stats)
	return stats
}

// collectDurations sums each root analyzer's own action durations plus the
// duration of any non-root dependency action owned exclusively by that root
// analyzer. Shared prerequisites (such as inspect) are not double-counted.
func collectDurations(graph *checker.Graph) map[string]time.Duration {
	durations := make(map[string]time.Duration)
	depOwners := make(map[*checker.Action]map[string]bool)

	for act := range graph.All() {
		if !act.IsRoot {
			continue
		}
		name := act.Analyzer.Name
		durations[name] += act.Duration
		markDepOwners(act, name, depOwners)
	}

	for dep, owners := range depOwners {
		if len(owners) != 1 {
			continue
		}
		for owner := range owners {
			durations[owner] += dep.Duration
		}
	}
	return durations
}

func markDepOwners(root *checker.Action, owner string, depOwners map[*checker.Action]map[string]bool) {
	queue := append([]*checker.Action(nil), root.Deps...)
	for len(queue) > 0 {
		dep := queue[0]
		queue = queue[1:]
		if dep.IsRoot {
			continue
		}
		owners := depOwners[dep]
		if owners == nil {
			owners = make(map[string]bool)
			depOwners[dep] = owners
		}
		if owners[owner] {
			continue
		}
		owners[owner] = true
		queue = append(queue, dep.Deps...)
	}
}

func collectDiagnostics(graph *checker.Graph, stats map[string]AnalyzerStats) {
	seen := make(map[diagKey]bool)
	for act := range graph.All() {
		if !act.IsRoot {
			continue
		}
		name := act.Analyzer.Name
		entry := stats[name]
		if act.Err != nil {
			entry.Errors++
			stats[name] = entry
			continue
		}
		for _, diag := range act.Diagnostics {
			key := makeDiagKey(act, diag)
			if seen[key] {
				continue
			}
			seen[key] = true
			entry.Diagnostics++
			if len(diag.SuggestedFixes) > 0 {
				entry.SuggestedFixes++
			}
		}
		stats[name] = entry
	}
}

func makeDiagKey(act *checker.Action, diag analysis.Diagnostic) diagKey {
	return diagKey{
		pos:      act.Package.Fset.Position(diag.Pos),
		end:      act.Package.Fset.Position(diag.End),
		message:  diag.Message,
		analyzer: act.Analyzer.Name,
	}
}

// CountFixedDiagnostics counts deduplicated root diagnostics with suggested
// fixes per analyzer for a single fix pass.
func CountFixedDiagnostics(graph *checker.Graph) map[string]int {
	counts := make(map[string]int)
	if graph == nil {
		return counts
	}
	seen := make(map[diagKey]bool)
	for act := range graph.All() {
		if !isSuccessfulRoot(act) {
			continue
		}
		for _, diag := range act.Diagnostics {
			if len(diag.SuggestedFixes) == 0 {
				continue
			}
			key := makeDiagKey(act, diag)
			if seen[key] {
				continue
			}
			seen[key] = true
			counts[act.Analyzer.Name]++
		}
	}
	return counts
}

func isSuccessfulRoot(act *checker.Action) bool {
	if !act.IsRoot {
		return false
	}
	return act.Err == nil
}

// MergePassStats accumulates per-analyzer durations from prev into next while
// keeping next's diagnostic, suggested-fix, and error counts.
func MergePassStats(prev, next map[string]AnalyzerStats) map[string]AnalyzerStats {
	merged := make(map[string]AnalyzerStats, max(len(prev), len(next)))
	for name, entry := range prev {
		merged[name] = AnalyzerStats{
			DurationMs: entry.DurationMs,
			Fixed:      entry.Fixed,
		}
	}
	for name, entry := range next {
		cur := merged[name]
		cur.DurationMs += entry.DurationMs
		cur.Diagnostics = entry.Diagnostics
		cur.SuggestedFixes = entry.SuggestedFixes
		cur.Errors = entry.Errors
		merged[name] = cur
	}
	return merged
}

// ApplyFixedCounts adds applied fix counts per analyzer into stats.
func ApplyFixedCounts(stats map[string]AnalyzerStats, fixed map[string]int) {
	for name, count := range fixed {
		entry := stats[name]
		entry.Fixed += count
		stats[name] = entry
	}
}
