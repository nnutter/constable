// Package testpackage reports test files whose package declaration does not
// match the repository's blackbox/whitebox file naming convention.
package testpackage

import (
	"cmp"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/nnutter/constable/internal/codes"
	"github.com/nnutter/constable/internal/generated"
	"github.com/nnutter/constable/internal/report"
)

// Analyzer checks that *_test.go files declare an external _test package and
// *_internal_test.go (or internal_test.go) files declare the package under test.
var Analyzer = &analysis.Analyzer{
	Name: "testpackage",
	Doc:  "reports test files whose package declaration does not match their file name",
	Run:  run,
}

// knownOS and knownArch mirror Go's internal/syslist tables for GOOS/GOARCH
// filename suffixes. "unix" is intentionally excluded because Go only treats
// it as a //go:build tag, not a filename suffix.
var knownOS = map[string]bool{
	"aix":       true,
	"android":   true,
	"darwin":    true,
	"dragonfly": true,
	"freebsd":   true,
	"hurd":      true,
	"illumos":   true,
	"ios":       true,
	"js":        true,
	"linux":     true,
	"nacl":      true,
	"netbsd":    true,
	"openbsd":   true,
	"plan9":     true,
	"solaris":   true,
	"wasip1":    true,
	"windows":   true,
	"zos":       true,
}

var knownArch = map[string]bool{
	"386":         true,
	"amd64":       true,
	"amd64p32":    true,
	"arm":         true,
	"armbe":       true,
	"arm64":       true,
	"arm64be":     true,
	"loong64":     true,
	"mips":        true,
	"mipsle":      true,
	"mips64":      true,
	"mips64le":    true,
	"mips64p32":   true,
	"mips64p32le": true,
	"ppc":         true,
	"ppc64":       true,
	"ppc64le":     true,
	"riscv":       true,
	"riscv64":     true,
	"s390":        true,
	"s390x":       true,
	"sparc":       true,
	"sparc64":     true,
	"wasm":        true,
}

type testFileName struct {
	root     string
	osArch   string
	internal bool
}

func (t testFileName) blackboxFile(basePkg string) string {
	return cmp.Or(t.root, basePkg) + t.osArch + "_test.go"
}

func (t testFileName) whiteboxFile() string {
	if t.root == "" {
		return "internal" + t.osArch + "_test.go"
	}
	return t.root + "_internal" + t.osArch + "_test.go"
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		checkFile(pass, file)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, file *ast.File) {
	if generated.Skipped(file) || isNilName(file) {
		return
	}
	tf := pass.Fset.File(file.Pos())
	if tf == nil {
		return
	}
	base := filepath.Base(tf.Name())
	parsed, ok := parseTestFile(base)
	if !ok {
		return
	}
	basePkg, isExternal := strings.CutSuffix(file.Name.Name, "_test")
	if basePkg == "" {
		return
	}
	reportTestFile(pass, file, tf, base, parsed, basePkg, isExternal)
}

func reportTestFile(pass *analysis.Pass, file *ast.File, tf *token.File, base string, parsed testFileName, basePkg string, isExternal bool) {
	if isExternal {
		if !parsed.internal {
			return
		}
		pass.Report(analysis.Diagnostic{
			Pos:      file.Name.Pos(),
			End:      file.Name.End(),
			Category: codes.Name(codes.TestpackageInternalFileIsBlackbox{}),
			Message:  report.InternalTestFileShouldBeRenamed(base, parsed.blackboxFile(basePkg), basePkg),
		})
		return
	}
	blackboxPossible := canBeBlackbox(pass, file, tf, basePkg)
	if parsed.internal {
		if !blackboxPossible {
			return
		}
		pass.Report(analysis.Diagnostic{
			Pos:      file.Name.Pos(),
			End:      file.Name.End(),
			Category: codes.Name(codes.TestpackageInternalFileCanBeBlackbox{}),
			Message:  report.InternalTestFileCanBeBlackbox(base, parsed.blackboxFile(basePkg), basePkg),
		})
		return
	}
	if blackboxPossible {
		diag := analysis.Diagnostic{
			Pos:      file.Name.Pos(),
			End:      file.Name.End(),
			Category: codes.Name(codes.TestpackageCanBeBlackbox{}),
			Message:  report.TestFileCanBeBlackbox(base, basePkg),
		}
		if fix := blackboxFix(pass, file, tf, basePkg); fix != nil {
			diag.SuggestedFixes = []analysis.SuggestedFix{*fix}
		}
		pass.Report(diag)
		return
	}
	pass.Report(analysis.Diagnostic{
		Pos:      file.Name.Pos(),
		End:      file.Name.End(),
		Category: codes.Name(codes.TestpackagePackageMismatch{}),
		Message:  report.TestPackageMismatch(parsed.whiteboxFile(), parsed.blackboxFile(basePkg), basePkg),
	})
}

func parseTestFile(base string) (testFileName, bool) {
	stem, ok := strings.CutSuffix(base, "_test.go")
	if !ok || isEmpty(stem) {
		return testFileName{}, false
	}
	prefix, osArch := splitOSArch(stem)
	if prefix == "internal" {
		return testFileName{osArch: osArch, internal: true}, true
	}
	if root, ok := strings.CutSuffix(prefix, "_internal"); ok && hasRoot(root) {
		return testFileName{root: root, osArch: osArch, internal: true}, true
	}
	return testFileName{root: prefix, osArch: osArch}, true
}

func splitOSArch(stem string) (string, string) {
	if strings.Contains(stem, ".") {
		return stem, ""
	}
	parts := strings.Split(stem, "_")
	n := len(parts)
	if n >= 3 && isKnownOS(parts[n-2]) && isKnownArch(parts[n-1]) {
		return strings.Join(parts[:n-2], "_"), "_" + parts[n-2] + "_" + parts[n-1]
	}
	if n >= 2 && isKnownOSOrArch(parts[n-1]) {
		return strings.Join(parts[:n-1], "_"), "_" + parts[n-1]
	}
	return stem, ""
}

func isNilName(file *ast.File) bool {
	return file.Name == nil
}

func isEmpty(s string) bool {
	return s == ""
}

func hasRoot(root string) bool {
	return root != ""
}

func isKnownOS(s string) bool {
	return knownOS[s]
}

func isKnownArch(s string) bool {
	return knownArch[s]
}

func isKnownOSOrArch(s string) bool {
	return isKnownOS(s) || isKnownArch(s)
}
