---
name: constable
description: Use constable to check Go packages with its analyzers, explain each diagnostic code that it reports, and repair the diagnostic.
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

Each diagnostic has the form `file:line:col: message [analyzer/code]` and goes to stderr.
Exit status `0` means no diagnostic, `3` means at least one diagnostic, and `1` means constable failed.
An invocation that finds no diagnostic succeeds silently.

Further flags:

- `-json` prints JSON and always exits `0`.
  Each diagnostic carries a `code` field.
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

## Repair a diagnostic

Work through the diagnostics in this order.

1. Run `constable ./...`.
1. Read the `[analyzer/code]` suffix of each diagnostic, without the brackets, and drop a code that appears more than once.
1. Run `constable explain <code>...` with the codes that remain.
   It prints the guidance for each code, one section per code.
1. Repair each diagnostic as its guidance says.
1. Re-run constable and the package tests.

`constable explain list` prints every code with a one-line summary.
A bare analyzer name prints every code of that analyzer, as in `constable explain pure`.
An unknown code prints nothing to stdout and exits `1`.

The guidance for a code states what the analyzer checks, the message that it prints, the repair steps, and the cases that a fix skips.
Read it before you edit the code, because one message can have more than one cause.

## Fixes

`-fix` applies the fixes that the analyzers suggest.
The guidance for a code says which files the fix skips, so run `constable explain <code>` before you edit a skipped file by hand.

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

Diagnostics that remain after the fixes are printed, and the command exits unsuccessfully.
With `-fix-commits`, each commit message is `Refactor: Apply constable's <analyzer> fixes`.

## Contracts

Two directives state a contract for a function or a method:

- `//constable:nonmutating` states that the function does not change state that the caller can observe through its arguments or its receiver.
- `//constable:pure` states that the function has no observable effect beyond its return values.
  It includes the non-mutating contract.
  It also forbids global writes and goroutines, and calls that read the clock, the random source, or the environment, or that perform I/O.

Put the exact directive immediately before the declaration, with no space between `//` and `constable:`.

```go
//constable:nonmutating
func ReadValue(p *int) int {
	return *p
}
```

Run `constable explain nonmutating` or `constable explain pure` for the mutations and effects that count, the allowed code, and the limits of each check.

The checks find effects in one function body at a time.
They do not model a call to a helper function, and they do not prove that a function is free of side effects.
When a run is clean, inspect the implementation before you claim that a function meets its contract.
