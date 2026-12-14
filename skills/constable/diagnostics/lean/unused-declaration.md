# lean/unused-declaration

An unexported declaration in the package has no use.

## Messages

```text
unused unexported function helper is never used
unused unexported type buffer is never used
unused unexported variable counter is never used
unused unexported constant limit is never used
```

## Repair

Run the fix,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix deletes the reported declaration, including its doc comment, and removes imports that only the deleted declaration used.

Delete the declaration by hand when the fix skips it.
The fix skips a generated file, a file with build constraints or Go directives, a file that uses cgo, a file whose import block holds comments, a file with comments that no declaration owns, a declaration that does not start its own line, and a single constant from a grouped block.

## Limits

The check finds package-local unused declarations only: unexported functions, types, variables, and constants.
It does not report methods, struct fields, unused parameters, exported symbols, or constants in a group that uses `iota` or hides a value.
Unused parameters may exist to satisfy an interface, and exported symbols may be used in another package, so package-local evidence cannot prove either one dead.
A symbol referenced in any file of the package, including via `var _ = x`, counts as used.
The entry points `init` and `main` are never reported.

## Validate

Re-run only this analyzer: `constable -lean ./...`
Narrow `./...` to the packages that you changed when you know them.
