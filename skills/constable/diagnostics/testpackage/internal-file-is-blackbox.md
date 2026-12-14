# testpackage/internal-file-is-blackbox

An internal test file uses `package <pkg>_test`, so it is a blackbox test with an internal file name.

## Message

```text
foo_internal_test.go uses 'package foo_test' and should be renamed to foo_test.go
```

## Repair

Rename the file to the blackbox name that the message gives, such as `foo_internal_test.go` to `foo_test.go`.
The `package` declaration already has the blackbox form, so no other change is necessary.

An internal file name (`*_internal_test.go` or `internal_test.go`) is only for whitebox tests that need internal access.
A trailing `GOOS` or `GOARCH` file-name suffix is preserved.
The rule applies to `package main` too: `main_internal_test.go` uses `package main`, and `main_test.go` uses `package main_test`.

## Validate

Re-run only this analyzer: `constable -testpackage ./...`
Narrow `./...` to the packages that you changed when you know them.
