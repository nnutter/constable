# testify/use-assert

A test uses a `testing` failure call that does not stop the test, but testify's `assert` reports the values that differ.

## Message

```text
use testify/assert instead of testing.Error
```

These calls are reported: `t.Error`, `t.Errorf`, and `t.Fail`.

## Repair

1. Replace the `testing` call with the testify call, and add the import.
1. Prefer a specific assertion, such as `assert.Equal` or `assert.NoError`, because it prints the values that differ.

`assert` does not stop the test, the same as `t.Error`.

## Validate

Re-run only this analyzer: `constable -testify ./...`
Narrow `./...` to the packages that you changed when you know them.
