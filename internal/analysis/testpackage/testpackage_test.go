package testpackage_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nnutter/constable/internal/analysis/testpackage"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testpackage.Analyzer, "p", "bareinternal", "mainpkg", "g")
}

func TestSuggestedFixes(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), testpackage.Analyzer, "fix")
}

func TestAnalyzerPlatformSuffixes(t *testing.T) {
	dir := t.TempDir()
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	wantLine := func(pkgDecl, msg string) string {
		return fmt.Sprintf("package %s // want %q\n", pkgDecl, regexp.QuoteMeta(msg))
	}
	wantInternalLine := func(pkgDecl, msg string) string {
		return fmt.Sprintf("package %s // want %q\n\nfunc init() { secret() }\n", pkgDecl, regexp.QuoteMeta(msg))
	}
	okLine := func(pkgDecl string) string {
		return fmt.Sprintf("package %s\n", pkgDecl)
	}
	okInternalLine := func(pkgDecl string) string {
		return fmt.Sprintf("package %s\n\nfunc init() { secret() }\n", pkgDecl)
	}

	writeFiles(t, filepath.Join(dir, "src", "plat"), map[string]string{
		"plat.go":                                              "package plat\n\nfunc secret() {}\n",
		fmt.Sprintf("ok_%s_test.go", goos):                     okLine("plat_test"),
		fmt.Sprintf("ok_%s_test.go", goarch):                   okLine("plat_test"),
		fmt.Sprintf("ok_%s_%s_test.go", goos, goarch):          okLine("plat_test"),
		fmt.Sprintf("ok_internal_%s_test.go", goos):            okInternalLine("plat"),
		fmt.Sprintf("ok_internal_%s_test.go", goarch):          okInternalLine("plat"),
		fmt.Sprintf("ok_internal_%s_%s_test.go", goos, goarch): okInternalLine("plat"),
		fmt.Sprintf("internal_%s_test.go", goos):               okInternalLine("plat"),
		fmt.Sprintf("bad_%s_test.go", goos): wantInternalLine(
			"plat",
			fmt.Sprintf(
				"whitebox tests should go in bad_internal_%s_test.go and use 'package plat'; blackbox tests should go in bad_%s_test.go and use 'package plat_test'",
				goos, goos,
			),
		),
		fmt.Sprintf("bad_%s_%s_test.go", goos, goarch): wantInternalLine(
			"plat",
			fmt.Sprintf(
				"whitebox tests should go in bad_internal_%s_%s_test.go and use 'package plat'; blackbox tests should go in bad_%s_%s_test.go and use 'package plat_test'",
				goos, goarch, goos, goarch,
			),
		),
		fmt.Sprintf("bad_internal_%s_test.go", goos): wantLine(
			"plat_test",
			fmt.Sprintf("bad_internal_%s_test.go uses 'package plat_test' and should be renamed to bad_%s_test.go", goos, goos),
		),
		fmt.Sprintf("bad_internal_%s_test.go", goarch): wantLine(
			"plat_test",
			fmt.Sprintf("bad_internal_%s_test.go uses 'package plat_test' and should be renamed to bad_%s_test.go", goarch, goarch),
		),
		fmt.Sprintf("bad_internal_%s_%s_test.go", goos, goarch): wantLine(
			"plat_test",
			fmt.Sprintf("bad_internal_%s_%s_test.go uses 'package plat_test' and should be renamed to bad_%s_%s_test.go", goos, goarch, goos, goarch),
		),
		fmt.Sprintf("unnecessary_internal_%s_test.go", goos): wantLine(
			"plat",
			fmt.Sprintf("unnecessary_internal_%s_test.go does not need internal access; rename to unnecessary_%s_test.go and use 'package plat_test'", goos, goos),
		),
	})

	writeFiles(t, filepath.Join(dir, "src", "platbare"), map[string]string{
		"platbare.go": "package platbare\n",
		fmt.Sprintf("internal_%s_%s_test.go", goos, goarch): wantLine(
			"platbare_test",
			fmt.Sprintf("internal_%s_%s_test.go uses 'package platbare_test' and should be renamed to platbare_%s_%s_test.go", goos, goarch, goos, goarch),
		),
	})

	analysistest.Run(t, dir, testpackage.Analyzer, "plat", "platbare")
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for name, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
}
