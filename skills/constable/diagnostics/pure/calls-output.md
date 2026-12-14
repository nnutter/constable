# pure/calls-output

A `//constable:pure` function prints.

## Message

```text
//constable:pure function calls fmt.Println
```

The message names the call.
These calls are reported:

- `fmt.Print`, `fmt.Printf`, `fmt.Println`, `fmt.Fprint`, `fmt.Fprintf`, and `fmt.Fprintln`.
- Every call from `log`.
- The builtins `print` and `println`.

## Repair

1. Return the text, and let the caller print it.
1. Delete the directive when the function must write output.

Pure formatting stays allowed, such as `fmt.Sprintf`.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
