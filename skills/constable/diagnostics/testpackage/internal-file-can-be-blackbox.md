# testpackage/internal-file-can-be-blackbox

An internal test file does not use internal access, so it does not need the internal file name.

## Message

```text
foo_internal_test.go does not need internal access; rename to foo_test.go and use 'package foo_test'
```

## Repair

1. Rename the file to the blackbox name that the message gives.
1. Change the `package` declaration to `<pkg>_test`, and qualify the package-scope references.

An internal file name (`*_internal_test.go` or `internal_test.go`) is only for whitebox tests that need internal access: unexported symbols, cross-file internal helpers, or `package main` symbols.
When the test needs none of them, the blackbox form tests the exported surface only, which is the surface that callers use.
A trailing `GOOS` or `GOARCH` file-name suffix is preserved.

## Validate

Re-run only this analyzer: `constable -testpackage ./...`
Narrow `./...` to the packages that you changed when you know them.
