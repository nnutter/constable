# errcheck/unchecked-error

A function call returns an error, and the code does not check it.

## Message

```text
unchecked error
```

The diagnostic marks the call that returns the error, so the position states which call to repair.

## Repair

1. Handle the error: check it, return it, or wrap it with context.
1. Assign it to `_` only when the code discards it on purpose.

```go
if err := os.Remove(name); err != nil {
	return fmt.Errorf("remove %s: %w", name, err)
}
```

errcheck comes from another module, and its flags keep the analyzer name as a prefix.
Run `constable -flags` for the list, for example `-errcheck.blank`.

## Validate

Re-run only this analyzer: `constable -errcheck ./...`
Narrow `./...` to the packages that you changed when you know them.
