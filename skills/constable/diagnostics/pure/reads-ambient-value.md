# pure/reads-ambient-value

A `//constable:pure` function reads a value that the process supplies.

## Message

```text
//constable:pure function reads os.Args
```

These reads are reported: `os.Args`, `os.Stdout`, `os.Stderr`, `os.Stdin`, and `time.Local`.

## Repair

1. Pass the value in as a parameter, so the caller decides it.
1. Return a value that the caller derives from the ambient value.

A read of any other global is allowed.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
