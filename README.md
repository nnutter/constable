# constable

constable is a static analysis tool for Go.

The first analyzer checks functions annotated with `//constable:nonmutating`.
An annotated function must not mutate caller-visible state through parameters or method receivers.

## Installation

Standard `go install` installation,

```sh
go install github.com/nnutter/constable/cmd/constable@latest
```

## Usage

Run `constable` on your Go packages,

```sh
constable ./...
```

constable skips files that carry the standard generated-code comment, `// Code generated ... DO NOT EDIT.`.
A diagnostic in such a file is not actionable because the next run of the generator overwrites the file.
Set `-include-generated` to report in them anyway,

```sh
constable -include-generated ./...
```

## Diagnostic codes

Every diagnostic carries a code that names the analyzer and the kind of repair.
The text output appends the code to the message, and the JSON output adds a `code` field,

```text
main.go:12:2: unused unexported function helper is never used [lean/unused-declaration]
```

Ask for the repair of a code with `constable explain`,

```sh
constable explain lean/unused-declaration
constable explain lean pure/calls-clock   # several codes
constable explain pure                    # every code of one analyzer
constable explain list                    # every code with a one-line summary
```

A code has the form `<analyzer>/<code>`, and the code names the repair, so `pure/calls-clock` and `pure/calls-output` need different changes.
The guidance for a code states what the analyzer checks, the message that it prints, the repair steps, and the cases that a fix skips.
A bare analyzer name prints every code of that analyzer, and a repeated code prints once.
An unknown code prints an error with no guidance and exits `1`.
`constable help explain` describes the command.

The guidance is embedded in the binary, so it needs no network access and no checkout of the repository.
The fragments live in `skills/constable/diagnostics`, and the test in `skills/constable/analyzers_test.go` fails when a code and the analyzers disagree.

## Pure

The pure analyzer checks functions annotated with `//constable:pure`.
A pure function has no observable effect beyond its return values.
It forbids every caller-visible mutation that the nonmutating analyzer forbids, and also forbids package-global writes, `go` spawns, and calls that read the clock, random, environment, or perform I/O.

```go
//constable:pure
func F(p *int) int {
	return *p // allowed: read only
}

//constable:pure
func G() {
	// reported: reads the clock
	_ = time.Now()
}
```

A pure function that reads a global is allowed.
A pure function that writes a global is reported.

The banned calls are `time.Now` and friends, any `math/rand` call, `os` environment and file calls (except error predicates), `fmt` and `log` printing, and the `print` and `println` builtins.
Reads of `os.Args` and `time.Local` are reported too.
Pure functions are deterministic given their arguments, so they are safe to reorder, parallelize, or test without flaky setup.

## Example

This function is reported because it mutates through a pointer parameter,

```go
//constable:nonmutating
func F(p *int) {
	*p = 1
}
```

This function is allowed because it only reads through the pointer parameter,

```go
//constable:nonmutating
func F(p *int) int {
	return *p
}
```

This method is allowed because a scalar field assignment on a value receiver mutates only the receiver copy,

```go
type Count struct{ n int }

//constable:nonmutating
func (c Count) Increment() Count {
	c.n++
	return c
}
```

This method is reported because the slice field is mutated for the caller,

```go
type Buffer struct{ data []byte }

//constable:nonmutating
func (b Buffer) ClearFirstByte() {
	b.data[0] = 0
}
```

## Complexity

The complexity analyzer reports functions and methods whose cyclomatic complexity exceeds a limit.
Complexity starts at 1 and adds 1 for each `if`, `for`, `range`, `case`, `select` clause, `&&`, and `||`.
Closures fold into the enclosing function and default clauses count.

```sh
constable ./...
constable -complexity.limit=15 ./...
```

The limit defaults to 10 and is configured with `-complexity.limit`.

## Predicates

The predicates analyzer reports `&&` and `||` operands, except the first, that are not predicate-function calls.
The first operand always executes, so coverage observes short-circuiting through the rest.

```go
if a && b { // reported: use a && isB()
}

if a && isB() { // allowed
}
```

The check also covers `for` conditions and bool assignments such as `c := a && b`, including negated variables, field and map access, and comparisons.

## Lean

The lean analyzer reports unused unexported declarations: functions, types, variables, and constants that nothing in the package references.
Deleting dead declarations keeps the package small, so readers and agents hold less context in mind.

```go
// reported: nothing calls unused
func unused() {}
```

The check stays precise on purpose.
Methods, struct fields, unused parameters, and exported symbols are not reported.
Constants in a group that uses `iota` or hides a value are not reported either, because removing one member would renumber the rest.
Unused parameters may exist to satisfy an interface, and exported symbols may be used outside the package, so package-local evidence cannot prove either one dead.

## Unmodified

The unmodified analyzer reports a variable declared with `var` that is never modified after its initialization and whose initializer is a constant expression, so the declaration can use `const` instead.

```go
var answer = 42 // reported: use const answer = 42
```

The check covers package-level and local `var` declarations.
It does not report a variable that is assigned later, incremented, has its address taken, is mutated through a pointer-receiver method, or is initialized from a non-constant expression.
Exported package-level variables are not reported, because another package may assign to them.

A variable that must stay `var` can be suppressed with a `//nolint:unmodified` comment on its declaration, or above the declaration block to suppress every variable in it.
A bare `//nolint` does not suppress this analyzer; the comment must name `unmodified`.

## Testpackage

The testpackage analyzer checks that test file names match their package declarations, separating blackbox tests from whitebox tests:

- `*_test.go` files must declare an external `package <pkg>_test` (blackbox tests).
- `*_internal_test.go` files and `internal_test.go` are only for whitebox tests that need internal access (unexported symbols, cross-file internal helpers, or `package main` symbols), and must declare `package <pkg>`.
  An internal-named test file that can be a blackbox test (or already uses `package <pkg>_test`) is reported to be renamed to `*_test.go` and use `package <pkg>_test`.

Go's trailing `GOOS` and `GOARCH` filename suffixes (such as `foo_linux_test.go` or `foo_internal_linux_amd64_test.go`) are preserved when matching the suffix, and the convention applies to `package main` as well (`main_test.go` uses `package main_test`; `main_internal_test.go` uses `package main`).

## Fixes

`-fix` applies the fixes that the analyzers suggest, and `-fix -diff` prints the change instead of writing it.

```sh
constable -fix ./...
constable -fix -diff ./...
```

The methodical, lean, unmodified, and testpackage analyzers suggest fixes.
Methodical places every method of a reported type directly after the type declaration, in order, and a method that lives in another file moves into the file that declares its type.
Lean deletes unused unexported declarations and removes imports that only the deleted declaration used.
Unmodified replaces `var` with `const` for a reported variable.
A grouped `var` declaration only receives that fix when every variable in the declaration can become a constant; otherwise the variables are still reported, but without a suggested fix.
Testpackage promotes `*_test.go` files from `package <pkg>` to `package <pkg>_test` when blackbox testing is possible, adding the package import and qualifying package-scope references.
It skips the fix when the file uses unexported or internal symbols, references `package main` symbols, or hits collisions, shadowing, or commented import blocks, and it never downgrades `*_internal_test.go` files from `package <pkg>_test` to `package <pkg>`.

A move fixes the import blocks of both files:

- The new file gains the imports that the moved method needs.
- The old file loses the imports that no declaration uses any more.

A move is conservative, because the analyzer must be sure that the result compiles and reads well:

- The fix skips the move when the new file already binds a needed name to another package, or when the import block that it would edit holds comments.
- The fix skips generated files, files with build constraints, Go directives, or a build suffix in the file name, files that use cgo, files with comments that no declaration owns, and declarations that do not start their own line.

Diagnostics that remain after the fixes are printed, and the command exits unsuccessfully.

With `-fix-commits`, constable commits the fixes itself, one commit per analyzer:

```sh
constable -fix -fix-commits ./...
```

Each commit message is `Refactor: Apply constable's <analyzer> fixes`, and each commit contains every file that analyzer fixed.
A file that several analyzers fixed lands in one commit naming them all, such as `Refactor: Apply constable's lean + unmodified fixes`.
`-fix-commits` requires `-fix` and cannot be combined with `-diff`.
No commit is created when no file changes or when applying the fixes fails.
If Git cannot create a commit, for example because no author identity is configured or a hook rejects it, the command exits unsuccessfully.

## Embedded analyzers

constable runs four analyzers from other modules: `errcheck`, `sumtype`, `testifylint`, and `nilaway`.
Each keeps its upstream name, so its flags keep the upstream prefix, such as `-errcheck.blank`, `-sumtype.include-shared-interfaces`, and `-testifylint.disable-all`.
Run `constable -flags` for the complete list.
Each embedded analyzer skips files that carry the generated-code comment, the same as the constable analyzers.
Each embedded analyzer reports one code, so `constable explain errcheck`, `constable explain sumtype`, `constable explain testifylint`, and `constable explain nilaway` print the guidance for it.

### errcheck

Reports an error that the code discards.

### sumtype

Reports a type switch over a sum type that omits a variant.
Mark the interface with `//sumtype:decl` and the switch must cover every variant.

### testifylint

Reports a test that misuses testify.

### nilaway

Reports a nil value that flows to a dereference.

NilAway reads every package that it loads by default, which costs seconds and gigabytes and reports flows that the code under analysis cannot fix.
constable limits it to the main modules of the packages that it analyzes.
Two flags change the choice,

```sh
# Analyze the packages in this module, and no other package.
constable -nilaway_config.include-pkgs=example.com/my/module ./...

# Analyze every package, including dependencies and the standard library.
constable -nilaway.include-all-pkgs ./...
```

An explicit `-nilaway_config.include-pkgs` wins over `-nilaway.include-all-pkgs`, and both win over the default.
The `nilaway_config` prefix is the name of the analyzer that holds the configuration, not the name of the analyzer that reports the diagnostic.
The driver registers the flags of a required analyzer, so that flag reaches the analyzer that reads it.

## Metrics

constable appends one JSON line per run to `$XDG_STATE_HOME/analysis-metrics/events.jsonl` (falling back to `~/.local/state/analysis-metrics/events.jsonl`).
Each record captures the run mode, exit code, load and analysis durations, package count, fix passes, files fixed, and per-analyzer counts (`duration_ms`, `diagnostics`, `suggested_fixes`, `fixed`, `errors`).

When the metrics file cannot be written, constable prints one labeled warning and continues, for example:

```text
constable: warning: analysis metrics not recorded: mkdir /home/user/.local/state/analysis-metrics: read-only file system
```

The warning never goes to stdout, never changes the exit code, and never uses the `file:line:col:` shape of a lint diagnostic.
Hook runners and agents read that shape as a failing check, so the warning would look like a constable failure.

- Pass `-no-metrics` or set `ANALYSIS_METRICS_DISABLE=1` to disable metrics recording.
- Set `ANALYSIS_METRICS_PATH` to override the output file path.
- Set `ANALYSIS_CONTEXT` (for example `agent`) to label how constable was invoked; when unset, constable detects `ci`, `hook`, or `manual`.

Example query with DuckDB:

```sql
SELECT tool, key AS analyzer, count(*) AS runs, sum(value.diagnostics) AS diagnostics, sum(value.fixed) AS fixed, avg(value.duration_ms) AS avg_ms
FROM read_json_auto('~/.local/state/analysis-metrics/events.jsonl'), unnest(map_entries(analyzers))
GROUP BY tool, analyzer;
```

## Development

Run all fixes,

```sh
mise run fix
```

Run all tests,

```sh
mise run test
```

Run all checks,

```sh
mise run check
```
