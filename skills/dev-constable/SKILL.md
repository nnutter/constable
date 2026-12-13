---
name: dev-constable
description: Follow constable's Go coding guidelines while writing or editing code to prevent analyzer diagnostics before static validation.
---

# Go Constable Guidelines

Follow these rules when writing or editing Go code in a repository checked by `constable`, then validate with `constable ./...`.

- **Methods (`methodical`)**: Place every method in the same file directly after its type declaration, grouped together and sorted alphabetically by name (generic methods last).
- **Dead code (`lean`)**: Do not leave unused unexported functions, types, variables, or constants.
- **Constants (`unmodified`)**: Use `const` instead of `var` for unexported or local variables that are never modified and have constant initializers.
- **Compound conditionals (`predicates`)**: In `&&` and `||` expressions, make every operand after the first a predicate function call returning `bool` (for example, `a && isB()`), not a bare variable, comparison, or field/map access.
- **Complexity (`complexity`)**: Keep each function's cyclomatic complexity at or below 10 (1 + each `if`, `for`, `range`, `case`, `default`, `select` clause, `&&`, `||`, including closures); extract domain-named helpers.
- **Non-mutating (`nonmutating`)**: In `//constable:nonmutating` functions and methods, do not write through pointer, slice, or map parameters, receivers, or aliases; copy or return a new value instead.
- **Pure (`pure`)**: In `//constable:pure` functions and methods, follow `nonmutating` and avoid global writes, `go` statements, clock/rand/env reads (`time.Now`, `math/rand`, `os.Args`, `time.Local`), and I/O (`os`, `fmt.Print*`, `log`, `print`/`println`); pass dependencies in.
- **Errors (`errcheck`)**: Handle every returned error; assign to `_` only when discarding intentionally.
- **Nil safety (`nilaway`)**: Prevent nil dereferences by initializing values at declaration, checking for nil, or returning early.
- **Sum types (`sumtype`)**: Handle every variant in type switches over `//sumtype:decl` interfaces.
- **Tests (`testify`, `testifylint`)**: Use `testify/assert` instead of `t.Error*`/`t.Fail` and `testify/require` instead of `t.Fatal*`/`t.FailNow`, preferring specific assertions such as `assert.Equal(t, expected, actual)` and `require.NoError`.
- **Test packages (`testpackage`)**: Put blackbox tests (`package <pkg>_test`) in `*_test.go` and whitebox tests (`package <pkg>`) in `*_internal_test.go` or `internal_test.go` (before any trailing `GOOS`/`GOARCH` suffix), including for `package main`.

Run `constable ./...` after edits to confirm zero diagnostics (use `constable -fix ./...` to auto-fix `lean`, `methodical`, `testpackage`, and `unmodified`).
