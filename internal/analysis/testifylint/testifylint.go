// Package testifylint adapts the testifylint analyzer to constable.
//
// constable embeds the analyzer from another module instead of reimplementing
// it, so this package holds the places where constable's own policy differs
// from the upstream default.
package testifylint

import (
	"golang.org/x/tools/go/analysis"

	"github.com/nnutter/testifylint/analyzer"

	"github.com/nnutter/constable/internal/generated"
)

// Analyzer reports tests that misuse testify. It is the upstream analyzer with
// constable's generated-file policy applied and with one diagnostic code for
// every report.
var Analyzer = generated.Skip(useMisuseCode(analyzer.New()))

// useMisuseCode replaces the checker name that testifylint records as the
// diagnostic category with no category at all, so every report carries the one
// code that constable documents for this analyzer.
//
// The message already starts with the checker name, so a reader keeps it.
func useMisuseCode(a *analysis.Analyzer) *analysis.Analyzer {
	coded := *a
	run := a.Run
	coded.Run = func(pass *analysis.Pass) (any, error) {
		filtered := *pass
		report := pass.Report
		filtered.Report = func(diag analysis.Diagnostic) {
			diag.Category = ""
			report(diag)
		}
		return run(&filtered)
	}
	return &coded
}
