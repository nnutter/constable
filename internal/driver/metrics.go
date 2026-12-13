package driver

import (
	"cmp"
	"log"
	"path/filepath"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/nnutter/constable/internal/metrics"
)

type runRecorder struct {
	opts            Options
	start           time.Time
	cwd             string
	repo            string
	packages        int
	loadDuration    time.Duration
	analyzeDuration time.Duration
	fixPasses       int
	filesFixed      int
	fixesApplied    bool
	analyzers       map[string]metrics.AnalyzerStats
	fixed           map[string]int
}

func (r *runRecorder) finish(exitCode int) {
	if r.opts.MetricsPath == "" {
		return
	}
	stats := r.analyzers
	if stats == nil {
		stats = make(map[string]metrics.AnalyzerStats)
	}
	if r.fixesApplied {
		metrics.ApplyFixedCounts(stats, r.fixed)
	}
	repo := r.repo
	if repo == "" && isNonEmpty(r.cwd) {
		repo = filepath.Base(r.cwd)
	}
	event := metrics.RunEvent{
		SchemaVersion:     metrics.SchemaVersion,
		Timestamp:         r.start.UTC(),
		Tool:              cmp.Or(r.opts.Tool, "constable"),
		Version:           cmp.Or(r.opts.Version, "devel"),
		Repo:              repo,
		Context:           cmp.Or(r.opts.MetricsContext, "manual"),
		Mode:              runMode(r.opts),
		ExitCode:          exitCode,
		DurationMs:        time.Since(r.start).Milliseconds(),
		LoadDurationMs:    r.loadDuration.Milliseconds(),
		AnalyzeDurationMs: r.analyzeDuration.Milliseconds(),
		Packages:          r.packages,
		FixPasses:         r.fixPasses,
		FilesFixed:        r.filesFixed,
		Analyzers:         stats,
	}
	if err := metrics.Append(r.opts.MetricsPath, event); err != nil {
		log.Printf("warning: analysis metrics not recorded: %v", err)
	}
}

func (r *runRecorder) recordAnalyze(d time.Duration, graph *checker.Graph, analyzers []*analysis.Analyzer) {
	r.analyzeDuration += d
	passStats := metrics.CollectGraph(graph, analyzers)
	if r.analyzers == nil {
		r.analyzers = passStats
		return
	}
	r.analyzers = metrics.MergePassStats(r.analyzers, passStats)
}

func (r *runRecorder) recordFixPass() {
	r.fixPasses++
}

func (r *runRecorder) recordFixesApplied(diff bool, filesFixed int) {
	if diff {
		return
	}
	r.filesFixed = filesFixed
	r.fixesApplied = true
}

func (r *runRecorder) recordLoad(d time.Duration, roots []*packages.Package, cwd string) {
	r.loadDuration += d
	if r.packages == 0 && hasRoots(roots) {
		r.packages = len(roots)
		r.repo = metrics.RepoFromPackages(roots, cwd)
	}
}

func (r *runRecorder) recordPassFixed(graph *checker.Graph) {
	if r.fixed == nil {
		r.fixed = make(map[string]int)
	}
	for name, count := range metrics.CountFixedDiagnostics(graph) {
		r.fixed[name] += count
	}
}

func newRunRecorder(opts Options) *runRecorder {
	return &runRecorder{
		opts:  opts,
		start: time.Now(),
	}
}

func runMode(opts Options) string {
	if !opts.Fix {
		return "check"
	}
	if opts.FixCommits {
		return "fix-commits"
	}
	if opts.Diff {
		return "fix-diff"
	}
	return "fix"
}

func hasRoots(roots []*packages.Package) bool {
	return len(roots) > 0
}

func isNonEmpty(s string) bool {
	return s != ""
}
