# testpackage/package-mismatch

A test file uses `package <pkg>` but it does not need internal access, so the file mixes the whitebox and blackbox conventions.

## Message

```text
whitebox tests should go in foo_internal_test.go and use 'package foo'; blackbox tests should go in foo_test.go and use 'package foo_test'
```

## Repair

Choose the form that the test needs.

- When the test needs internal access, rename the file to the whitebox name in the message and keep `package <pkg>`.
- When the test does not need internal access, rename the file to the blackbox name in the message and use `package <pkg>_test`.

An internal file name (`*_internal_test.go` or `internal_test.go`) is only for whitebox tests that need internal access: unexported symbols, cross-file internal helpers, or `package main` symbols.
The rule applies to `package main` too: `main_internal_test.go` uses `package main`, and `main_test.go` uses `package main_test`.
A trailing `GOOS` or `GOARCH` file-name suffix is preserved.

## Validate

Re-run only this analyzer: `constable -testpackage ./...`
Narrow `./...` to the packages that you changed when you know them.
