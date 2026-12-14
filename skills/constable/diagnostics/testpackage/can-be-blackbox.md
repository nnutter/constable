# testpackage/can-be-blackbox

A test file uses `package <pkg>` but it can use `package <pkg>_test`, so the test reads like a caller of the package.

## Message

```text
foo_test.go can be a blackbox test and should use 'package foo_test'
```

## Repair

Run the fix,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix updates the `package` declaration, adds the target package import when needed, and qualifies package-scope references.

Change the file by hand when the fix skips it.
The fix skips a file that depends on unexported symbols, cross-file test helpers, or `package main` symbols, and it skips a file when the rewrite would introduce a declaration collision or shadowing, or would edit a commented import block.
When the test does need internal access, use the whitebox form: move the test into `<name>_internal_test.go` with `package <pkg>`.
A trailing `GOOS` or `GOARCH` file-name suffix is preserved.

## Validate

Re-run only this analyzer: `constable -testpackage ./...`
Narrow `./...` to the packages that you changed when you know them.
