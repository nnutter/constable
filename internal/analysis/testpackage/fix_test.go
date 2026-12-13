package testpackage_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nnutter/constable/internal/analysis/testpackage"
)

type capturedFix struct {
	file    string
	message string
	edits   int
}

func inspectTestPackage(t *testing.T, dir string, pkgs ...string) []capturedFix {
	t.Helper()
	var diagnostics []capturedFix
	analyzer := &analysis.Analyzer{
		Name: "capturetestpackage",
		Doc:  "capture testpackage diagnostics",
		Run: func(pass *analysis.Pass) (any, error) {
			pass.Report = func(d analysis.Diagnostic) {
				edits := 0
				for _, fix := range d.SuggestedFixes {
					edits += len(fix.TextEdits)
				}
				tf := pass.Fset.File(d.Pos)
				name := ""
				if tf != nil {
					name = filepath.Base(tf.Name())
				}
				diagnostics = append(diagnostics, capturedFix{
					file:    name,
					message: d.Message,
					edits:   edits,
				})
			}
			return testpackage.Analyzer.Run(pass)
		},
	}
	analysistest.Run(t, dir, analyzer, pkgs...)
	return diagnostics
}

func findFixDiagnostic(t *testing.T, diagnostics []capturedFix, file string) capturedFix {
	t.Helper()
	for _, d := range diagnostics {
		if d.file == file {
			return d
		}
	}
	require.Fail(t, "missing diagnostic for "+file, "%+v", diagnostics)
	return capturedFix{}
}

func TestBlackboxFixSkips(t *testing.T) {
	cases := []struct {
		name  string
		pkg   string
		files map[string]string
		check string
	}{
		{
			name: "unexported function",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\nfunc secret() int { return 1 }\n",
				"target_test.go": "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { _ = secret() }\n",
			},
			check: "target_test.go",
		},
		{
			name: "unexported struct field selector",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\ntype Box struct { secret int }\n",
				"target_test.go": "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { var b Box; _ = b.secret }\n",
			},
			check: "target_test.go",
		},
		{
			name: "unexported method selector",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\ntype Box struct{}\n\nfunc (Box) secretMethod() {}\n",
				"target_test.go": "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { var b Box; b.secretMethod() }\n",
			},
			check: "target_test.go",
		},
		{
			name: "unexported keyed composite literal field",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\ntype Box struct { secret int }\n",
				"target_test.go": "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { _ = Box{secret: 1} }\n",
			},
			check: "target_test.go",
		},
		{
			name: "unkeyed composite literal of struct with unexported field",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\ntype Box struct { Exported, secret int }\n",
				"target_test.go": "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { _ = Box{1, 2} }\n",
			},
			check: "target_test.go",
		},
		{
			name: "package main referencing main symbol",
			pkg:  "mainpkg",
			files: map[string]string{
				"main.go":        "package main\n\nfunc Run() {}\n\nfunc main() {}\n",
				"target_test.go": "package main\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { Run() }\n",
			},
			check: "target_test.go",
		},
		{
			name: "cross-file incoming helper reference",
			pkg:  "p",
			files: map[string]string{
				"p.go":                   "package p\n",
				"other_internal_test.go": "package p\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) { helper() }\n",
				"target_test.go":         "package p\n\nfunc helper() {}\n",
			},
			check: "target_test.go",
		},
		{
			name: "cross-file outgoing exported test helper reference",
			pkg:  "p",
			files: map[string]string{
				"p.go":                   "package p\n",
				"other_internal_test.go": "package p\n\nfunc ExportedHelper() {}\n",
				"target_test.go":         "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { ExportedHelper() }\n",
			},
			check: "target_test.go",
		},
		{
			name: "method declared on external type",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\ntype Box struct{}\n",
				"target_test.go": "package p\n\nfunc (Box) testOnly() {}\n",
			},
			check: "target_test.go",
		},
		{
			name: "local variable shadowing package name",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\nfunc Answer() int { return 42 }\n",
				"target_test.go": "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { p := 1; _ = p + Answer() }\n",
			},
			check: "target_test.go",
		},
		{
			name: "universe identifier shadowed by package name",
			pkg:  "len",
			files: map[string]string{
				"len.go":         "package len\n\nfunc Answer() int { return 42 }\n",
				"target_test.go": "package len\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { _ = len([]int{1}) + Answer() }\n",
			},
			check: "target_test.go",
		},
		{
			name: "import already binding package name",
			pkg:  "p",
			files: map[string]string{
				"other/other.go":   "package other\n\nfunc X() int { return 1 }\n",
				"p/p.go":           "package p\n\nfunc Answer() int { return 42 }\n",
				"p/target_test.go": "package p\n\nimport (\n\t\"testing\"\n\n\tp \"other\"\n)\n\nfunc TestX(t *testing.T) { _ = p.X() + Answer() }\n",
			},
			check: "target_test.go",
		},
		{
			name: "commented import block",
			pkg:  "p",
			files: map[string]string{
				"p.go":           "package p\n\nfunc Answer() int { return 42 }\n",
				"target_test.go": "package p\n\nimport (\n\t// keep comment\n\t\"testing\"\n)\n\nfunc TestX(t *testing.T) { _ = Answer() }\n",
			},
			check: "target_test.go",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if strings.Contains(tc.name, "import already binding") {
				for rel, content := range tc.files {
					pkgDir := filepath.Dir(rel)
					writeFiles(t, filepath.Join(dir, "src", pkgDir), map[string]string{filepath.Base(rel): content})
				}
			} else {
				writeFiles(t, filepath.Join(dir, "src", tc.pkg), tc.files)
			}
			diagnostics := inspectTestPackage(t, dir, tc.pkg)
			require.Zero(t, findFixDiagnostic(t, diagnostics, tc.check).edits)
		})
	}
}

func TestInternalTestNoFix(t *testing.T) {
	cases := []struct {
		name        string
		files       map[string]string
		check       string
		wantMessage string
	}{
		{
			name: "external package in internal test file",
			files: map[string]string{
				"p.go":                    "package p\n\nfunc Answer() int { return 42 }\n",
				"target_internal_test.go": "package p_test\n\nimport (\n\t\"p\"\n\t\"testing\"\n)\n\nfunc TestX(t *testing.T) { _ = p.Answer() }\n",
			},
			check:       "target_internal_test.go",
			wantMessage: "target_internal_test.go uses 'package p_test' and should be renamed to target_test.go",
		},
		{
			name: "aliased import in internal test file",
			files: map[string]string{
				"p.go":                    "package p\n\nfunc Answer() int { return 42 }\n",
				"target_internal_test.go": "package p_test\n\nimport (\n\tf \"p\"\n\t\"testing\"\n)\n\nfunc TestX(t *testing.T) { _ = f.Answer() }\n",
			},
			check:       "target_internal_test.go",
			wantMessage: "target_internal_test.go uses 'package p_test' and should be renamed to target_test.go",
		},
		{
			name: "unnecessary internal test file",
			files: map[string]string{
				"p.go":                    "package p\n\nfunc Answer() int { return 42 }\n",
				"target_internal_test.go": "package p\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { _ = Answer() }\n",
			},
			check:       "target_internal_test.go",
			wantMessage: "target_internal_test.go does not need internal access; rename to target_test.go and use 'package p_test'",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, filepath.Join(dir, "src", "p"), tc.files)
			diagnostics := inspectTestPackage(t, dir, "p")
			diag := findFixDiagnostic(t, diagnostics, tc.check)
			require.Equal(t, tc.wantMessage, diag.message)
			require.Zero(t, diag.edits)
		})
	}
}

func TestFixShapes(t *testing.T) {
	dir := t.TempDir()

	writeFiles(t, filepath.Join(dir, "src", "mainpkg"), map[string]string{
		"main.go":             "package main\n\nfunc main() {}\n",
		"main_test.go":        "package main // want \"main_test.go can be a blackbox test and should use 'package main_test'\"\n\nimport \"testing\"\n\nfunc TestMain(t *testing.T) {}\n",
		"main_test.go.golden": "package main_test // want \"main_test.go can be a blackbox test and should use 'package main_test'\"\n\nimport \"testing\"\n\nfunc TestMain(t *testing.T) {}\n",
	})

	writeFiles(t, filepath.Join(dir, "src", "example.com", "lib"), map[string]string{
		"lib.go":                   "package lib\n\nfunc Answer() int { return 42 }\n",
		"no_import_test.go":        "package lib // want \"no_import_test.go can be a blackbox test and should use 'package lib_test'\"\n\nvar _ = Answer()\n",
		"no_import_test.go.golden": "package lib_test // want \"no_import_test.go can be a blackbox test and should use 'package lib_test'\"\n\nimport \"example.com/lib\"\n\nvar _ = lib.Answer()\n",
		"block_test.go":            "package lib // want \"block_test.go can be a blackbox test and should use 'package lib_test'\"\n\nimport (\n\t\"testing\"\n)\n\nfunc TestBlock(t *testing.T) { _ = Answer() }\n",
		"block_test.go.golden":     "package lib_test // want \"block_test.go can be a blackbox test and should use 'package lib_test'\"\n\nimport (\n\t\"testing\"\n\n\t\"example.com/lib\"\n)\n\nfunc TestBlock(t *testing.T) { _ = lib.Answer() }\n",
		"upgrade_test.go":          "package lib // want \"upgrade_test.go can be a blackbox test and should use 'package lib_test'\"\n\nimport \"testing\"\n\nfunc TestUpgrade(t *testing.T) { _ = Answer() }\n",
		"upgrade_test.go.golden":   "package lib_test // want \"upgrade_test.go can be a blackbox test and should use 'package lib_test'\"\n\nimport (\n\t\"testing\"\n\n\t\"example.com/lib\"\n)\n\nfunc TestUpgrade(t *testing.T) { _ = lib.Answer() }\n",
	})

	analysistest.RunWithSuggestedFixes(t, dir, testpackage.Analyzer, "mainpkg", "example.com/lib")
}
