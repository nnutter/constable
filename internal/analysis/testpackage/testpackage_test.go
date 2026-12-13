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

func TestAnalyzerPlatformSuffixes(t *testing.T) {
	dir := t.TempDir()
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	wantLine := func(pkgDecl, whiteboxFile, blackboxFile, basePkg string) string {
		msg := fmt.Sprintf(
			"whitebox tests should go in %s and use 'package %s'; blackbox tests should go in %s and use 'package %s_test'",
			whiteboxFile, basePkg, blackboxFile, basePkg,
		)
		return fmt.Sprintf("package %s // want %q\n", pkgDecl, regexp.QuoteMeta(msg))
	}
	okLine := func(pkgDecl string) string {
		return fmt.Sprintf("package %s\n", pkgDecl)
	}

	writeFiles(t, filepath.Join(dir, "src", "plat"), map[string]string{
		"plat.go":                                              "package plat\n",
		fmt.Sprintf("ok_%s_test.go", goos):                     okLine("plat_test"),
		fmt.Sprintf("ok_%s_test.go", goarch):                   okLine("plat_test"),
		fmt.Sprintf("ok_%s_%s_test.go", goos, goarch):          okLine("plat_test"),
		fmt.Sprintf("ok_internal_%s_test.go", goos):            okLine("plat"),
		fmt.Sprintf("ok_internal_%s_test.go", goarch):          okLine("plat"),
		fmt.Sprintf("ok_internal_%s_%s_test.go", goos, goarch): okLine("plat"),
		fmt.Sprintf("internal_%s_test.go", goos):               okLine("plat"),
		fmt.Sprintf("bad_%s_test.go", goos): wantLine(
			"plat",
			fmt.Sprintf("bad_internal_%s_test.go", goos),
			fmt.Sprintf("bad_%s_test.go", goos),
			"plat",
		),
		fmt.Sprintf("bad_%s_%s_test.go", goos, goarch): wantLine(
			"plat",
			fmt.Sprintf("bad_internal_%s_%s_test.go", goos, goarch),
			fmt.Sprintf("bad_%s_%s_test.go", goos, goarch),
			"plat",
		),
		fmt.Sprintf("bad_internal_%s_test.go", goos): wantLine(
			"plat_test",
			fmt.Sprintf("bad_internal_%s_test.go", goos),
			fmt.Sprintf("bad_%s_test.go", goos),
			"plat",
		),
		fmt.Sprintf("bad_internal_%s_test.go", goarch): wantLine(
			"plat_test",
			fmt.Sprintf("bad_internal_%s_test.go", goarch),
			fmt.Sprintf("bad_%s_test.go", goarch),
			"plat",
		),
		fmt.Sprintf("bad_internal_%s_%s_test.go", goos, goarch): wantLine(
			"plat_test",
			fmt.Sprintf("bad_internal_%s_%s_test.go", goos, goarch),
			fmt.Sprintf("bad_%s_%s_test.go", goos, goarch),
			"plat",
		),
	})

	writeFiles(t, filepath.Join(dir, "src", "platbare"), map[string]string{
		"platbare.go": "package platbare\n",
		fmt.Sprintf("internal_%s_%s_test.go", goos, goarch): wantLine(
			"platbare_test",
			fmt.Sprintf("internal_%s_%s_test.go", goos, goarch),
			fmt.Sprintf("platbare_%s_%s_test.go", goos, goarch),
			"platbare",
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
