# pure/calls-os

A `//constable:pure` function reads the environment or performs I/O through `os`.

## Message

```text
//constable:pure function calls os.Getenv
```

The message names the call.
Every call from `os` is reported, except these pure calls:

- The error predicates `os.IsNotExist`, `os.IsExist`, `os.IsPermission`, and `os.IsTimeout`.
- The accessor `File.Name`.

## Repair

1. Pass the value in as a parameter, such as the result of `os.Getenv`.
1. Return the data instead of reading or writing a file in the function.
1. Delete the directive when the function must touch the environment or the file system.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
