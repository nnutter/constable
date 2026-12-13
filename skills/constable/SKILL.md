---
name: constable
description: Use constable to check Go packages with its analyzers and to repair each diagnostic that it reports.
---

# Go Constable

`constable` is a static analysis tool for Go.
It runs a set of analyzers on each package and prints one diagnostic per line.
Use it to check a change, and to hold a repository rule in a hook or in CI.

## Run it

Run it from the module root,

```sh
constable ./...
```

Each diagnostic has the form `file:line:col: message` and goes to stderr.
Exit status `0` means no diagnostic, `3` means at least one diagnostic, and `1` means constable failed.
An invocation that finds no diagnostic succeeds silently.

Further flags:

- `-json` prints JSON and always exits `0`.
- `-c N` prints N lines of source around each reported line.
- `-fix` writes the fixes, and `-fix -diff` prints them as a diff and writes nothing.
- `-fix -fix-commits` writes the fixes and commits them per analyzer as `Refactor: Apply constable's <analyzer> fixes`.
  It cannot be combined with `-diff`.
- `-<analyzer>=false` turns off one analyzer, for example `-complexity=false`.
- `-flags` lists every flag, and `help <analyzer>` describes one analyzer.

A file that carries the generated-code comment `// Code generated ... DO NOT EDIT.` is skipped, because the next run of the generator overwrites it.
Change such a file through its generator.
`-include-generated` reports in it anyway.

An exit status `1` with `analysis skipped due to errors in package` means the package does not build.
Fix the build error first, then run constable again.

## Repair each diagnostic

### nonmutating

```text
//constable:nonmutating function mutates pointer parameter p
//constable:nonmutating function mutates parameter s
//constable:nonmutating function deletes from map parameter m
//constable:nonmutating method mutates receiver r
```

The statement writes to data that the caller owns.
The non-mutating contract section below lists the writes that count.
The message names the origin: `pointer parameter` for a write through a pointer, `parameter` for a slice, a map, or another reference, `receiver` for a method receiver, and `deletes` for `delete` on a map.
Repair it in this order:

1. Stop the write.
   Copy the data and write to the copy, or return a new value for the caller to assign.
1. Delete the directive when the function must change caller-visible state, because the contract is wrong for that function.

`p = nil` on its own reports nothing, but the caller's data still changes when the code also writes through `p`.
Do not hide a diagnostic by assigning a new value to the parameter.
Prefer the copy or the new value.

### pure

```text
//constable:pure function mutates pointer parameter p
//constable:pure function writes global counter
//constable:pure function spawns goroutine
//constable:pure function calls time.Now
//constable:pure function calls fmt.Println
//constable:pure function reads os.Args
```

`//constable:pure` is the non-mutating contract plus determinism.
It forbids every write the `nonmutating` check forbids, and also forbids package-global writes, `go` spawns, and calls that read the clock, random, environment, or perform I/O.
Repair it in this order:

1. Move the effect to the caller.
   Pass the clock, random source, or environment value in as a parameter, or return the value instead of printing it.
   Write through the parameter value the caller passed, not through a global.
1. Delete the directive when the function must have an observable effect, because the contract is wrong for that function.

The pure contract section below lists the effects that count.

### lean

```text
unused unexported function helper is never used
unused unexported type buffer is never used
unused unexported variable counter is never used
unused unexported constant limit is never used
```

Run the fix,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix deletes the reported declaration, including its doc comment, and removes imports that only the deleted declaration used.

Delete the declaration by hand when the fix skips it.
The fix skips a generated file, a file with build constraints or Go directives, a file that uses cgo, a file whose import block holds comments, a file with comments that no declaration owns, a declaration that does not start its own line, and a single constant from a grouped block.

### methodical

```text
method Read of type Buffer should be in same file as type definition
method Append of type Buffer should be sorted before method Read
method Len of type Buffer should be grouped with method Read
```

Run the fix,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix moves every method of the reported type directly after the type declaration.
It orders those methods by name, with a generic method after the non-generic methods.
It adds the imports that a moved method needs and removes the imports that the old file no longer uses.

Move a method by hand when the fix skips it.
The fix skips a generated file, a file with build constraints or Go directives, a file that uses cgo, a file whose import block holds comments, a file with comments that no declaration owns, and a declaration that does not start its own line.

### unmodified

```text
variable answer is never modified and should be a constant
```

Run the fix,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix replaces `var` with `const` for the reported variable.

Change the declaration by hand when the fix skips it.
The fix skips a grouped `var` declaration unless every variable in the declaration can become a constant.
Exported package-level variables are not reported, because another package may assign to them.

A variable that must stay `var` can be suppressed with a `//nolint:unmodified` comment on its declaration, or above the declaration block to suppress every variable in it.
A bare `//nolint` does not suppress this analyzer; the comment must name `unmodified`.

### predicates

```text
use predicate function instead of "b" in compound conditional
```

The quoted text is the operand to replace.
Move that operand into a function that returns `bool`, and call the function in its place,

```go
func isB() bool { return b }

if a && isB() { // was: if a && b {
```

A variable does not satisfy the analyzer.
Only a call does.

### testify

```text
use testify/assert instead of testing.Error
use testify/require instead of testing.Fatal
```

Replace the `testing` call with the testify call, and add the import.
`assert` does not stop the test, so it replaces `t.Error`, `t.Errorf`, and `t.Fail`. `require` stops the test, so it replaces `t.Fatal`, `t.Fatalf`, and `t.FailNow`.
Prefer a specific assertion, such as `assert.Equal` or `require.NoError`, because it prints the values that differ.

### testpackage

```text
foo_internal_test.go uses 'package foo_test' and should be renamed to foo_test.go
foo_internal_test.go does not need internal access; rename to foo_test.go and use 'package foo_test'
foo_test.go can be a blackbox test and should use 'package foo_test'
whitebox tests should go in foo_internal_test.go and use 'package foo'; blackbox tests should go in foo_test.go and use 'package foo_test'
```

Internal test files (`*_internal_test.go` or `internal_test.go`) are only for tests that need internal access (unexported symbols, cross-file internal helpers, or `package main` symbols):

- When the diagnostic names `*_test.go` and `package <pkg>_test`, prefer making the test blackbox.
- For `*_test.go` in `package <pkg>` that uses internal symbols, either convert it to blackbox or rename it to `<name>_internal_test.go` (preserving any trailing `GOOS`/`GOARCH` filename suffix).
- This applies to `package main` as well (`main_test.go` uses `package main_test`; `main_internal_test.go` uses `package main`).

Run the fix to promote `*_test.go` files from `package <pkg>` to `package <pkg>_test` when blackbox testing is possible,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix updates the `package` declaration, adds the target package import when needed, and qualifies package-scope references.
It never downgrades `*_internal_test.go` files to whitebox, and skips `*_test.go` files that depend on unexported symbols, cross-file test helpers, `package main` symbols, or when rewriting would introduce a declaration collision, shadowing, or edit a commented import block.

### complexity

```text
cyclomatic complexity 12 exceeds limit 10 (function Busy)
```

Extract branches into smaller functions until the count is at or below the limit.
Extract a branch when you can give the new function a name from the problem domain, such as `isOverdue` or `hasOpenInvoice`.
That name states the fact that the condition tests, so the reader sees the rule instead of the steps.
A name that only restates the steps, such as `checkFlagsAndReturnTwo`, does not help the reader.
When only that kind of name fits, the branch is not a good candidate for extraction.
Split the function somewhere else.
When the function is one coherent rule, raise the limit instead.
The count starts at 1 and adds 1 for each `if`, `for`, `range`, `case`, and `select` clause, `&&`, and `||`.
A closure adds to the function that holds it, and a `default` clause counts.
`-complexity.limit=15` raises the limit for the whole run.
Say why in the change when you use it.

### errcheck, sumtype, testifylint, and nilaway

These analyzers come from other modules.
Their messages, flags, and repairs are theirs.

| Analyzer | Message | Repair |
| --- | --- | --- |
| `errcheck` | `unchecked error` | Handle the error. Assign it to `_` only when the code discards it on purpose. |
| `sumtype` | `missing cases for Square` | Add the case for the variant, or add a `default` clause and set `-sumtype.default-signifies-exhaustive`. |
| `testifylint` | text that names a testify check | Follow the message. The check name states the misuse, such as `expected-actual`, `formatter`, or `require-error`. |
| `nilaway` | `Potential nil panic detected` | Remove the nil flow: check the value, return early, or initialize it where it is declared. |

The embedded analyzers have more flags than this document lists.
Their flags keep the analyzer name as a prefix, such as `-errcheck.blank` or `-testifylint.disable-all`.

NilAway reads every package that it loads by default, which costs seconds and gigabytes.
constable limits it to the main modules of the packages that it analyzes.
Set `-nilaway_config.include-pkgs=example.com/my/module` to choose the packages, or `-nilaway.include-all-pkgs` to analyze the dependencies and the standard library too.
Suppress a report that the code cannot fix with a `//nolint:nilaway` comment on the reported statement.

## The non-mutating contract

`//constable:nonmutating` states that the function or method does not change state that the caller can observe through its arguments or its receiver.
The check does not prove that the function is pure or free of side effects.

Put the exact directive immediately before the declaration, with no space between `//` and `constable:`.

```go
//constable:nonmutating
func ReadValue(p *int) int {
	return *p
}
```

The directive applies to functions and methods only.

### Reported mutations

- A write through a pointer parameter or a pointer receiver, such as `*p = 1`.
- A write to a slice element, a map entry, or a field that the parameter reaches.
- `delete` on a map parameter.
- A write to a reference-like field of a value receiver, such as a slice field.
- The same writes through an alias that a local variable holds.

```go
type Buffer struct{ data []byte }

//constable:nonmutating
func (b Buffer) ClearFirstByte() {
	b.data[0] = 0 // b.data shares the caller's backing array
}
```

Nested references count too, such as a write to an element of a slice of slices.

### Allowed code

- A new value for the parameter itself, such as `p = nil`.
- A write to a local variable, or to memory that the function allocates.
- A scalar field write on a value receiver, because that field belongs to the receiver copy.

```go
type Count struct{ n int }

//constable:nonmutating
func (c Count) Increment() Count {
	c.n++ // c is the receiver copy
	return c
}
```

## The pure contract

`//constable:pure` states that the function or method has no observable effect beyond its return values.
It includes the non-mutating contract and adds four more rules.

Put the exact directive immediately before the declaration, with no space between `//` and `constable:`.

```go
//constable:pure
func Add(a, b int) int {
	return a + b
}
```

The directive applies to functions and methods only.

### Reported effects

- Every write the non-mutating check reports, such as `*p = 1` through a pointer parameter.
- A write to a package-level variable, such as `counter++`, `globalMap["x"] = 1`, or `delete(globalMap, "x")`.
- A `go` statement that spawns a goroutine.
- A call that reads the clock: `time.Now`, `time.Since`, `time.Until`, `time.Sleep`, `time.After`, `time.AfterFunc`, `time.Tick`, `time.NewTicker`, `time.NewTimer`.
- Any call from `math/rand` or `math/rand/v2`.
- A call that reads the environment or performs I/O through `os`, except the error predicates `os.IsNotExist`, `os.IsExist`, `os.IsPermission`, `os.IsTimeout`, and the pure accessor `File.Name`.
- A call that prints through `fmt` (`Print`, `Printf`, `Println`, `Fprint`, `Fprintf`, `Fprintln`) or through `log`, or the builtins `print` and `println`.
- A read of `os.Args`, `os.Stdout`, `os.Stderr`, `os.Stdin`, or `time.Local`.

```go
var counter int

//constable:pure
func Bump() {
	counter++ // writes global counter
}
```

### Allowed code

- Reading a global, such as `return counter`, because a read by itself does not change state.
- Pure construction and pure queries, such as `time.Date`, `fmt.Sprintf`, `strings.ToUpper`, and `os.IsNotExist`.
- A write to a local variable or to memory the function allocates.
- A `panic` and its `recover`, because the panic is part of the function's own control flow.

## Workflow

1. Identify the functions and methods whose contract must not change caller-owned data.
1. Add `//constable:nonmutating` immediately before each of them.
1. Run `constable ./...`.
1. Repair each diagnostic with the advice above.
1. Re-run constable and the package tests before you finalize the change.

## Scope and limits

The non-mutating check finds direct writes in one function body: assignment, `++`, `--`, index writes, field writes, and `delete`.
It does not model a call to a helper function, a write through `append`, or an indirect path such as an interface method or a function value.
It is not a general immutability checker, and it does not by itself guarantee that a function has no I/O, global state changes, goroutines, reflection, or unsafe operations.
The analyzer recognizes only the `nonmutating` directive.

When a run is clean, inspect the implementation before you claim that it is fully non-mutating.

The pure check finds the effects in the pure contract in one function body.
It does not model a call to a helper function, so a pure function that calls an impure helper passes until the helper is also checked or the transitive effect is made explicit.
It does not check `net`, `io.Writer` implementations, reflection, `unsafe`, `cgo`, or assembly, and it does not prove that a function never blocks.
The analyzer recognizes only the `pure` directive.

When a run is clean, inspect the implementation before you claim that it is fully pure.

The lean check finds package-local unused declarations only: unexported functions, types, variables, and constants.
It does not report methods, struct fields, unused parameters, exported symbols, or constants in a group that uses `iota` or hides a value.
Unused parameters may exist to satisfy an interface, and exported symbols may be used in another package, so package-local evidence cannot prove either one dead.
A symbol referenced in any file of the package, including via `var _ = x`, counts as used.
Entry points `init` and `main` are never reported.

When a run is clean, the package still holds exported surface that only a whole-program search can judge.
