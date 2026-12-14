package main_test

import (
	"bytes"
	"encoding/json/v2"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nnutter/gittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/constable/internal/metrics"
)

type module struct {
	GoMod []string
	Files map[string][]string
}

func repoRoot(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	return root
}

func loadTestdata(t *testing.T, rel string) []string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	require.NoError(t, err)
	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
}

func extractWants(lines []string) []string {
	var wants []string
	for _, line := range lines {
		_, after, ok := strings.Cut(line, `// want "`)
		if !ok {
			continue
		}
		before, _, ok := strings.Cut(after, `"`)
		if !ok {
			continue
		}
		wants = append(wants, before)
	}
	return wants
}

func assertDiagnostics(t *testing.T, output, moduleDir string, wants []string) {
	t.Helper()

	assert.NotContains(t, output, moduleDir)
	for _, want := range wants {
		assert.Contains(t, output, want)
	}
}

func TestCLIUsingAnalyzerTestData(t *testing.T) {
	binary := buildBinary(t)

	lines := loadTestdata(t, "internal/analysis/nonmutating/testdata/src/a/a.go")
	wants := extractWants(lines)

	moduleDir := writeModule(t, module{
		GoMod: []string{"module example.com/testdata", "", "go 1.26"},
		Files: map[string][]string{"a.go": lines},
	})
	output, err := runConstable(t, binary, moduleDir)
	require.Error(t, err)
	assertDiagnostics(t, output, moduleDir, wants)
}

func TestCLINonmutatingFail(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/failing",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": {
			"package failing",
			"",
			"//constable:nonmutating",
			"func F(p *int) {",
			"\t*p = 1",
			"}",
		}},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.Error(t, err)
	assert.Contains(t, output, "//constable:nonmutating function mutates pointer parameter p")
	assert.NotContains(t, output, moduleDir)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	require.NotEmpty(t, lines)
	assert.True(t, strings.HasPrefix(strings.TrimSpace(lines[0]), "a.go:5:2:"), "expected relative path, got: %s", lines[0])
}

func TestCLIDiagnosticCode(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{"module example.com/code", "", "go 1.26"},
		Files: map[string][]string{"a.go": {
			"package code",
			"",
			"//constable:nonmutating",
			"func F(p *int) {",
			"\t*p = 1",
			"}",
		}},
	})

	stdout, stderr, err := runConstableStreams(t, binary, moduleDir, []string{metrics.EnvDisable + "=1"})

	require.Error(t, err, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "//constable:nonmutating function mutates pointer parameter p [nonmutating/mutates-caller-state]")
}

func TestCLIDiagnosticCodeOfAnEmbeddedAnalyzer(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{"module example.com/code", "", "go 1.26"},
		Files: map[string][]string{"a.go": {
			"package code",
			"",
			"import \"os\"",
			"",
			"func F() {",
			"\tos.Remove(\"x\")",
			"}",
		}},
	})

	_, stderr, err := runConstableStreams(t, binary, moduleDir, []string{metrics.EnvDisable + "=1"})

	require.Error(t, err, stderr)
	assert.Contains(t, stderr, "unchecked error [errcheck/unchecked-error]")
}

func TestCLIPureCallCodes(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{"module example.com/purecodes", "", "go 1.26"},
		Files: map[string][]string{"a.go": {
			"package purecodes",
			"",
			"import (",
			"\t\"fmt\"",
			"\t\"math/rand\"",
			"\t\"os\"",
			"\t\"time\"",
			")",
			"",
			"//constable:pure",
			"func Clock() {",
			"\t_ = time.Now()",
			"}",
			"",
			"//constable:pure",
			"func Random() {",
			"\t_ = rand.Intn(2)",
			"}",
			"",
			"//constable:pure",
			"func Env() {",
			"\t_ = os.Getenv(\"X\")",
			"}",
			"",
			"//constable:pure",
			"func Output() {",
			"\tfmt.Println(\"x\")",
			"}",
			"",
			"//constable:pure",
			"func Ambient() {",
			"\t_ = os.Args",
			"}",
		}},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.Error(t, err)
	assert.Contains(t, output, "//constable:pure function calls time.Now [pure/calls-clock]")
	assert.Contains(t, output, "//constable:pure function calls rand.Intn [pure/calls-random]")
	assert.Contains(t, output, "//constable:pure function calls os.Getenv [pure/calls-os]")
	assert.Contains(t, output, "//constable:pure function calls fmt.Println [pure/calls-output]")
	assert.Contains(t, output, "//constable:pure function reads os.Args [pure/reads-ambient-value]")
}

func TestCLIJSONDiagnosticCode(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{"module example.com/code", "", "go 1.26"},
		Files: map[string][]string{"a.go": {
			"package code",
			"",
			"//constable:nonmutating",
			"func F(p *int) {",
			"\t*p = 1",
			"}",
		}},
	})

	stdout, stderr, err := runConstableStreams(t, binary, moduleDir, []string{metrics.EnvDisable + "=1"}, "-json")

	require.NoError(t, err, stderr)
	assert.Contains(t, stdout, `"code": "nonmutating/mutates-caller-state"`)
	assert.Contains(t, stdout, `"category": "mutates-caller-state"`)
}

func TestCLIMethodicalFail(t *testing.T) {
	binary := buildBinary(t)

	mLines := loadTestdata(t, "internal/analysis/methodical/testdata/src/m/m.go")
	otherLines := loadTestdata(t, "internal/analysis/methodical/testdata/src/m/other.go")
	wants := append(extractWants(mLines), extractWants(otherLines)...)

	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/methodical",
			"",
			"go 1.26",
		},
		Files: map[string][]string{
			"m.go":     mLines,
			"other.go": otherLines,
		},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.Error(t, err)
	assertDiagnostics(t, output, moduleDir, wants)
}

func TestCLITestifyFail(t *testing.T) {
	binary := buildBinary(t)

	lines := loadTestdata(t, "internal/analysis/testify/testdata/src/t/t.go")
	wants := extractWants(lines)

	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/testify",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": lines},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.Error(t, err)
	assertDiagnostics(t, output, moduleDir, wants)
}

func TestCLIRelativeSubdirectory(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/subdir",
			"",
			"go 1.26",
		},
		Files: map[string][]string{
			"a.go": {
				"package subdir",
			},
			"sub/b.go": {
				"package sub",
				"",
				"import \"testing\"",
				"",
				"func F(t *testing.T) {",
				"\tt.Fatal(\"boom\")",
				"}",
			},
		},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.Error(t, err)
	assert.Contains(t, output, "use testify/require instead of testing.Fatal")
	assert.NotContains(t, output, moduleDir)
	assert.Contains(t, output, "sub/b.go:6:4:")
}

func TestCLINonmutating(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/passing",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": {
			"package passing",
			"",
			"//constable:nonmutating",
			"func F(p *int) int {",
			"\treturn *p",
			"}",
		}},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.NoError(t, err, output)
	assert.Empty(t, output)
}

func TestCLIComplexityFail(t *testing.T) {
	binary := buildBinary(t)

	lines := loadTestdata(t, "internal/analysis/complexity/testdata/src/d/d.go")

	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/complexity",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": lines},
	})

	output, err := runConstable(t, binary, moduleDir, "-complexity.limit=2")

	require.Error(t, err)
	assert.Contains(t, output, "cyclomatic complexity 3 exceeds limit 2 (function TwoBranches)")
	assert.NotContains(t, output, moduleDir)
}

func TestCLIPredicatesFail(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/predicates",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": {
			"package predicates",
			"",
			"func F(a, b bool) {",
			"\tif a && b {",
			"\t\tprintln(\"both\")",
			"\t}",
			"}",
		}},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.Error(t, err)
	assert.Contains(t, output, `use predicate function instead of "b" in compound conditional`)
	assert.NotContains(t, output, moduleDir)
}

func TestCLIPredicatesPass(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/predicatespass",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": {
			"package predicates",
			"",
			"func isA() bool { return true }",
			"",
			"func isB() bool { return false }",
			"",
			"func F() {",
			"\tif isA() && isB() {",
			"\t\tprintln(\"both\")",
			"\t}",
			"}",
		}},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.NoError(t, err, output)
	assert.Empty(t, output)
}

func TestCLIUnmodifiedFail(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/unmodified",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": {
			"package unmodified",
			"",
			"var answer = 42",
			"",
			"func Use() int { return answer }",
		}},
	})

	output, err := runConstable(t, binary, moduleDir, "-unmodified")

	require.Error(t, err)
	assert.Contains(t, output, "variable answer is never modified and should be a constant")
	assert.NotContains(t, output, moduleDir)
}

func TestCLIUnmodifiedAssignedInTest(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/unmodifiedtest",
			"",
			"go 1.26",
		},
		Files: map[string][]string{
			"a.go": {
				"package unmodifiedtest",
				"",
				"var answer = 42",
				"",
				"func Use() int { return answer }",
			},
			"a_test.go": {
				"package unmodifiedtest",
				"",
				"import \"testing\"",
				"",
				"func TestUse(t *testing.T) {",
				"\tanswer = 7",
				"\t_ = Use()",
				"}",
			},
		},
	})

	output, err := runConstable(t, binary, moduleDir, "-unmodified")

	require.NoError(t, err, output)
	assert.Empty(t, output)
}

func TestCLIUnmodifiedFixCommits(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/unmodifiedfix",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": {
			"package unmodifiedfix",
			"",
			"var answer = 42",
			"",
			"func Use() int { return answer }",
		}},
	})
	git := func(args ...string) string {
		t.Helper()
		command := gittest.Command(t, moduleDir, args...)
		output, err := command.CombinedOutput()
		require.NoError(t, err, string(output))
		return string(output)
	}
	git("init", "-q")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	git("add", ".")
	git("commit", "-qm", "initial")

	output, err := runConstable(t, binary, moduleDir, "-unmodified", "-fix", "-fix-commits")
	require.NoError(t, err, output)
	assert.Empty(t, output)

	data, err := os.ReadFile(filepath.Join(moduleDir, "a.go"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "const answer = 42")
	assert.NotContains(t, string(data), "var answer")

	subjects := strings.Split(strings.TrimSpace(git("log", "--format=%s")), "\n")
	require.Len(t, subjects, 2)
	assert.Equal(t, "Refactor: Apply constable's unmodified fixes", subjects[0])
	assert.Equal(t, "initial", subjects[1])
	assert.Empty(t, strings.TrimSpace(git("status", "--porcelain")))
}

func TestCLIComplexityPass(t *testing.T) {
	binary := buildBinary(t)

	lines := loadTestdata(t, "internal/analysis/complexity/testdata/src/d/d.go")

	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/complexitypass",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": lines},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.NoError(t, err, output)
	assert.Empty(t, output)
}

func TestCLIEmbeddedAnalyzerFlags(t *testing.T) {
	binary := buildBinary(t)

	command := exec.Command(binary, "-flags")
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))

	// A flag of a required analyzer must reach the command line, because the
	// analyzer that constable embeds reads its configuration from it.
	for _, name := range []string{
		"errcheck",
		"errcheck.blank",
		"sumtype",
		"sumtype.include-shared-interfaces",
		"testifylint",
		"testifylint.disable-all",
		"nilaway",
		"nilaway.include-all-pkgs",
		"nilaway_config.include-pkgs",
	} {
		assert.Contains(t, string(output), `"`+name+`"`)
	}
}

func TestCLIEmbeddedNilawayPackages(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/nil",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"a.go": {
			"package nil",
			"",
			"type T struct{ X int }",
			"",
			"func F() {",
			"	var t *T",
			"	_ = t.X",
			"}",
		}},
	})

	// The package is out of scope, so nilaway must stay silent. This holds
	// only when the flag of the required configuration analyzer is parsed.
	output, err := runConstable(t, binary, moduleDir, "-nilaway_config.include-pkgs=example.com/other")
	require.NoError(t, err, output)
	assert.Empty(t, output)

	// The default covers the main module, and every package keeps the report.
	for _, args := range [][]string{{}, {"-nilaway.include-all-pkgs"}} {
		output, err = runConstable(t, binary, moduleDir, args...)
		require.Error(t, err, "args=%v output=%s", args, output)
		assert.Contains(t, output, "Potential nil panic detected", "args=%v", args)
	}
}

func TestCLIEmbeddedAnalyzersSkipGeneratedFiles(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/generated",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"gen.go": {
			"// Code generated by hand. DO NOT EDIT.",
			"",
			"package generated",
			"",
			"import \"os\"",
			"",
			"//sumtype:decl",
			"type Shape interface{ shape() }",
			"",
			"type Circle struct{}",
			"",
			"func (*Circle) shape() {}",
			"",
			"type Square struct{}",
			"",
			"func (*Square) shape() {}",
			"",
			"func F(s Shape) {",
			"\t_ = os.Remove(\"x\")",
			"\tswitch s.(type) {",
			"\tcase *Circle:",
			"\t}",
			"}",
		}},
	})

	output, err := runConstable(t, binary, moduleDir)

	require.NoError(t, err, output)
	assert.Empty(t, output)
}

func TestCLIIncludeGenerated(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/generated",
			"",
			"go 1.26",
		},
		Files: map[string][]string{"gen.go": {
			"// Code generated by hand. DO NOT EDIT.",
			"",
			"package generated",
			"",
			"import \"os\"",
			"",
			"func F() {",
			"\tos.Remove(\"x\")",
			"}",
			"",
			"//constable:nonmutating",
			"func G(p *int) {",
			"\t*p = 1",
			"}",
		}},
	})

	output, err := runConstable(t, binary, moduleDir)
	require.NoError(t, err, output)
	assert.Empty(t, output)

	// One flag turns the skip off for the analyzers that constable owns and for
	// the analyzers that it embeds.
	output, err = runConstable(t, binary, moduleDir, "-include-generated")
	require.Error(t, err, output)
	assert.Contains(t, output, "unchecked error")
	assert.Contains(t, output, "//constable:nonmutating function mutates pointer parameter p")
}

// runBinary runs the constable binary in an empty folder, so a command that
// reads no Go package does not depend on a module.
func runBinary(t *testing.T, binary string, args ...string) (stdout, stderr string, err error) {
	t.Helper()

	command := exec.Command(binary, args...)
	command.Dir = t.TempDir()
	command.Env = append(gittest.WithEnviron(), metrics.EnvDisable+"=1")
	var stdoutBuffer, stderrBuffer bytes.Buffer
	command.Stdout = &stdoutBuffer
	command.Stderr = &stderrBuffer
	err = command.Run()

	return stdoutBuffer.String(), stderrBuffer.String(), err
}

func TestCLIExplain(t *testing.T) {
	binary := buildBinary(t)

	t.Run("one code", func(t *testing.T) {
		stdout, stderr, err := runBinary(t, binary, "explain", "lean/unused-declaration")

		require.NoError(t, err, stderr)
		assert.Empty(t, stderr)
		assert.Contains(t, stdout, "# lean/unused-declaration")
		assert.Contains(t, stdout, "constable -fix")
	})

	t.Run("several codes in request order and once each", func(t *testing.T) {
		stdout, stderr, err := runBinary(t, binary, "explain", "pure/calls-clock", "lean/unused-declaration", "pure/calls-clock")

		require.NoError(t, err, stderr)
		assert.Equal(t, 1, strings.Count(stdout, "# pure/calls-clock"))
		assert.Equal(t, 1, strings.Count(stdout, "# lean/unused-declaration"))
		assert.Less(t, strings.Index(stdout, "# pure/calls-clock"), strings.Index(stdout, "# lean/unused-declaration"))
	})

	t.Run("list", func(t *testing.T) {
		stdout, stderr, err := runBinary(t, binary, "explain", "list")

		require.NoError(t, err, stderr)
		lines := strings.Split(strings.TrimSpace(stdout), "\n")
		assert.Len(t, lines, 24)
		assert.Contains(t, stdout, "nilaway/potential-nil-panic: ")
		for _, line := range lines {
			assert.Regexp(t, `^[a-z]+/[a-z-]+: \S`, line)
		}
	})

	t.Run("analyzer name", func(t *testing.T) {
		stdout, stderr, err := runBinary(t, binary, "explain", "testify")

		require.NoError(t, err, stderr)
		assert.Contains(t, stdout, "# testify/use-assert")
		assert.Contains(t, stdout, "# testify/use-require")
	})

	t.Run("unknown code", func(t *testing.T) {
		stdout, stderr, err := runBinary(t, binary, "explain", "lean/no-such-code")

		var exitErr *exec.ExitError
		require.ErrorAs(t, err, &exitErr)
		assert.Equal(t, 1, exitErr.ExitCode())
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, `unknown diagnostic code "lean/no-such-code"`)
		assert.Contains(t, stderr, "explain list")
	})

	t.Run("known code with an unknown code", func(t *testing.T) {
		stdout, _, err := runBinary(t, binary, "explain", "lean/unused-declaration", "lean/no-such-code")

		require.Error(t, err)
		assert.Empty(t, stdout, "an unknown code must not print a partial answer")
	})

	t.Run("no code", func(t *testing.T) {
		stdout, stderr, err := runBinary(t, binary, "explain")

		require.Error(t, err)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "usage:")
	})

	t.Run("help explain", func(t *testing.T) {
		stdout, stderr, err := runBinary(t, binary, "help", "explain")

		require.NoError(t, err, stderr)
		assert.Contains(t, stdout, "explain: print the repair guidance")
		assert.Contains(t, stdout, "explain list")
	})
}

func buildBinary(t *testing.T) string {
	t.Helper()

	return buildBinaryWithLDFlags(t)
}

func TestCLIVersionInjected(t *testing.T) {
	binary := buildBinaryWithLDFlags(t, "-X", "main.version=v9.9.9-test")
	want := strings.TrimSpace(filepath.Base(binary)) + " v9.9.9-test"

	for _, args := range [][]string{{"-V"}, {"-V=true"}} {
		command := exec.Command(binary, args...)
		output, err := command.CombinedOutput()
		require.NoError(t, err, "args=%v output=%s", args, output)
		assert.Equal(t, want, strings.TrimSpace(string(output)), "args=%v", args)
	}
}

func TestCLIVersionFull(t *testing.T) {
	binary := buildBinary(t)

	command := exec.Command(binary, "-V=full")
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))

	fields := strings.Fields(strings.TrimSpace(string(output)))
	require.GreaterOrEqual(t, len(fields), 3)
	assert.Equal(t, "version", fields[1])
	assert.Contains(t, fields[2], "devel")
	assert.True(t, strings.HasPrefix(fields[len(fields)-1], "buildID="), "got %q", strings.TrimSpace(string(output)))
}

func buildBinaryWithLDFlags(t *testing.T, ldflags ...string) string {
	t.Helper()

	repoRoot := repoRoot(t)

	tmpRoot := filepath.Join(repoRoot, "tmp")
	require.NoError(t, os.MkdirAll(tmpRoot, 0o755))
	t.Setenv("GOTMPDIR", tmpRoot)

	binary := filepath.Join(t.TempDir(), "constable")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	args := []string{"build", "-o", binary}
	if len(ldflags) > 0 {
		args = append(args, "-ldflags", strings.Join(ldflags, " "))
	}
	args = append(args, "./cmd/constable")
	command := exec.Command("go", args...)
	command.Dir = repoRoot
	command.Env = gittest.WithEnviron()
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))

	return binary
}

func writeModule(t *testing.T, m module) string {
	t.Helper()

	moduleDir := t.TempDir()
	files := map[string][]string{"go.mod": m.GoMod}
	maps.Copy(files, m.Files)
	for name, lines := range files {
		path := filepath.Join(moduleDir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644))
	}

	return moduleDir
}

func runConstable(t *testing.T, binary string, moduleDir string, extraArgs ...string) (string, error) {
	t.Helper()

	return runConstableWithEnv(t, binary, moduleDir, []string{metrics.EnvDisable + "=1"}, extraArgs...)
}

func runConstableWithEnv(t *testing.T, binary string, moduleDir string, extraEnv []string, extraArgs ...string) (string, error) {
	t.Helper()

	stdout, stderr, err := runConstableStreams(t, binary, moduleDir, extraEnv, extraArgs...)
	return stdout + stderr, err
}

// runConstableStreams runs the binary and returns stdout and stderr apart, so a
// test can tell a result from a notice.
func runConstableStreams(t *testing.T, binary string, moduleDir string, extraEnv []string, extraArgs ...string) (stdout, stderr string, err error) {
	t.Helper()

	args := append(append([]string{}, extraArgs...), "./...")
	command := exec.Command(binary, args...)
	command.Dir = moduleDir
	command.Env = append(gittest.WithEnviron(), extraEnv...)
	var stdoutBuffer, stderrBuffer bytes.Buffer
	command.Stdout = &stdoutBuffer
	command.Stderr = &stderrBuffer
	err = command.Run()

	return stdoutBuffer.String(), stderrBuffer.String(), err
}

// metricsWriteFailurePath returns a metrics path that no user can write,
// including root, because a regular file stands where a directory must be.
func metricsWriteFailurePath(t *testing.T) string {
	t.Helper()

	blocker := filepath.Join(t.TempDir(), "blocker")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	return filepath.Join(blocker, "events.jsonl")
}

func TestCLIMetricsWriteFailureIsWarning(t *testing.T) {
	binary := buildBinary(t)
	metricsFile := metricsWriteFailurePath(t)
	env := []string{
		metrics.EnvPath + "=" + metricsFile,
		metrics.EnvDisable + "=",
	}

	t.Run("clean run succeeds", func(t *testing.T) {
		moduleDir := writeModule(t, module{
			GoMod: []string{"module example.com/clean", "", "go 1.26"},
			Files: map[string][]string{"a.go": {"package clean", "", "func F() {}"}},
		})

		stdout, stderr, err := runConstableStreams(t, binary, moduleDir, env)

		require.NoError(t, err, stderr)
		assert.Empty(t, stdout, "the warning must not reach stdout")
		assert.Contains(t, stderr, "warning: analysis metrics not recorded")
		assert.Len(t, strings.Split(strings.TrimSpace(stderr), "\n"), 1, "the warning must stay one line")
		assert.NotRegexp(t, `(?m)^\S+:\d+:\d+: `, stderr,
			"the warning must not look like a lint diagnostic")
	})

	t.Run("failing run keeps its exit code", func(t *testing.T) {
		moduleDir := writeModule(t, module{
			GoMod: []string{"module example.com/failing", "", "go 1.26"},
			Files: map[string][]string{"a.go": {
				"package failing",
				"",
				"//constable:nonmutating",
				"func F(p *int) {",
				"\t*p = 1",
				"}",
			}},
		})

		_, stderr, err := runConstableStreams(t, binary, moduleDir, env)

		var exitErr *exec.ExitError
		require.ErrorAs(t, err, &exitErr)
		assert.Equal(t, 3, exitErr.ExitCode(), "diagnostics exit code, not a metrics failure")
		assert.Contains(t, stderr, "//constable:nonmutating function mutates pointer parameter p")
		assert.Contains(t, stderr, "warning: analysis metrics not recorded")
	})
}

func TestCLIMetricsDefaultPath(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{"module example.com/clean", "", "go 1.26"},
		Files: map[string][]string{"a.go": {"package clean", "", "func F() {}"}},
	})
	stateHome := t.TempDir()

	output, err := runConstableWithEnv(t, binary, moduleDir, []string{
		"XDG_STATE_HOME=" + stateHome,
		metrics.EnvPath + "=",
		metrics.EnvDisable + "=",
		metrics.EnvContext + "=agent",
	})
	require.NoError(t, err, output)

	metricsFile := filepath.Join(stateHome, "analysis-metrics", "events.jsonl")
	raw, err := os.ReadFile(metricsFile)
	require.NoError(t, err)

	var ev metrics.RunEvent
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(raw), &ev))
	assert.Equal(t, metrics.SchemaVersion, ev.SchemaVersion)
	assert.Equal(t, "example.com/clean", ev.Repo)
	assert.Equal(t, "agent", ev.Context)
	assert.Equal(t, "check", ev.Mode)
	assert.Equal(t, 0, ev.ExitCode)
	assert.Contains(t, ev.Analyzers, "nilaway")
	assert.Contains(t, ev.Analyzers, "lean")
}

func TestCLIMetricsOptOut(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{"module example.com/clean", "", "go 1.26"},
		Files: map[string][]string{"a.go": {"package clean", "", "func F() {}"}},
	})

	t.Run("no-metrics flag", func(t *testing.T) {
		metricsFile := filepath.Join(t.TempDir(), "events.jsonl")
		output, err := runConstableWithEnv(t, binary, moduleDir, []string{
			metrics.EnvPath + "=" + metricsFile,
			metrics.EnvDisable + "=",
		}, "-no-metrics")
		require.NoError(t, err, output)
		_, statErr := os.Stat(metricsFile)
		assert.ErrorIs(t, statErr, os.ErrNotExist)
	})

	t.Run("disable env var", func(t *testing.T) {
		metricsFile := filepath.Join(t.TempDir(), "events.jsonl")
		output, err := runConstableWithEnv(t, binary, moduleDir, []string{
			metrics.EnvPath + "=" + metricsFile,
			metrics.EnvDisable + "=1",
		})
		require.NoError(t, err, output)
		_, statErr := os.Stat(metricsFile)
		assert.ErrorIs(t, statErr, os.ErrNotExist)
	})
}

func TestCLITestPackage(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/testpkg",
			"",
			"go 1.26",
		},
		Files: map[string][]string{
			"a.go": {
				"package lib",
				"",
				"func secret() {}",
			},
			"a_test.go": {
				"package lib",
			},
			"a_internal_test.go": {
				"package lib_test",
			},
			"unnecessary_internal_test.go": {
				"package lib",
			},
			"unexported_test.go": {
				"package lib",
				"",
				"import \"testing\"",
				"",
				"func TestSecret(t *testing.T) { secret() }",
			},
			"cmd/app/main.go": {
				"package main",
				"",
				"func main() {}",
			},
			"cmd/app/main_test.go": {
				"package main",
			},
		},
	})

	output, err := runConstable(t, binary, moduleDir, "-testpackage")

	require.Error(t, err)
	assert.Contains(t, output, "a_test.go can be a blackbox test and should use 'package lib_test'")
	assert.Contains(t, output, "a_internal_test.go uses 'package lib_test' and should be renamed to a_test.go")
	assert.Contains(t, output, "unnecessary_internal_test.go does not need internal access; rename to unnecessary_test.go and use 'package lib_test'")
	assert.Contains(t, output, "whitebox tests should go in unexported_internal_test.go and use 'package lib'; blackbox tests should go in unexported_test.go and use 'package lib_test'")
	assert.Contains(t, output, "main_test.go can be a blackbox test and should use 'package main_test'")
}

func TestCLITestPackagePass(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/testpkgpass",
			"",
			"go 1.26",
		},
		Files: map[string][]string{
			"a.go": {
				"package lib",
				"",
				"func secret() {}",
			},
			"a_test.go": {
				"package lib_test",
			},
			"a_internal_test.go": {
				"package lib",
				"",
				"func init() { secret() }",
			},
			"internal_test.go": {
				"package lib",
				"",
				"func init() { secret() }",
			},
			"cmd/app/main.go": {
				"package main",
				"",
				"func helper() {}",
				"",
				"func main() {}",
			},
			"cmd/app/main_test.go": {
				"package main_test",
			},
			"cmd/app/main_internal_test.go": {
				"package main",
				"",
				"func init() { helper() }",
			},
		},
	})

	output, err := runConstable(t, binary, moduleDir, "-testpackage")

	require.NoError(t, err, output)
	assert.Empty(t, output)
}

func TestCLITestPackageFix(t *testing.T) {
	binary := buildBinary(t)
	moduleDir := writeModule(t, module{
		GoMod: []string{
			"module example.com/testpkgfix",
			"",
			"go 1.26",
		},
		Files: map[string][]string{
			"lib.go": {
				"package lib",
				"",
				"func Answer() int { return 42 }",
				"",
				"func secret() int { return 7 }",
			},
			"a_test.go": {
				"package lib",
				"",
				"import \"testing\"",
				"",
				"func TestA(t *testing.T) {",
				"\tif Answer() != 42 {",
				"\t\tt.Fatal()",
				"\t}",
				"}",
			},
			"b_internal_test.go": {
				"package lib_test",
				"",
				"import (",
				"\t\"testing\"",
				"",
				"\t\"example.com/testpkgfix\"",
				")",
				"",
				"func TestB(t *testing.T) {",
				"\tif lib.Answer() != 42 {",
				"\t\tt.Fatal()",
				"\t}",
				"}",
			},
			"unexported_test.go": {
				"package lib",
				"",
				"import \"testing\"",
				"",
				"func TestSecret(t *testing.T) {",
				"\tif secret() != 7 {",
				"\t\tt.Fatal()",
				"\t}",
				"}",
			},
		},
	})

	output, err := runConstable(t, binary, moduleDir, "-testpackage", "-fix")

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 3, exitErr.ExitCode())
	assert.Contains(t, output, "b_internal_test.go uses 'package lib_test' and should be renamed to b_test.go")
	assert.Contains(t, output, "whitebox tests should go in unexported_internal_test.go and use 'package lib'; blackbox tests should go in unexported_test.go and use 'package lib_test'")

	aContent, err := os.ReadFile(filepath.Join(moduleDir, "a_test.go"))
	require.NoError(t, err)
	assert.Contains(t, string(aContent), "package lib_test")
	assert.Contains(t, string(aContent), "\"example.com/testpkgfix\"")
	assert.Contains(t, string(aContent), "lib.Answer()")

	bContent, err := os.ReadFile(filepath.Join(moduleDir, "b_internal_test.go"))
	require.NoError(t, err)
	assert.Contains(t, string(bContent), "package lib_test")

	unexportedContent, err := os.ReadFile(filepath.Join(moduleDir, "unexported_test.go"))
	require.NoError(t, err)
	assert.Contains(t, string(unexportedContent), "package lib\n")

	testCmd := exec.Command("go", "test", "./...")
	testCmd.Dir = moduleDir
	testOut, testErr := testCmd.CombinedOutput()
	require.NoError(t, testErr, string(testOut))
}
