# testify/use-require

A test uses a `testing` failure call that stops the test, but testify's `require` reports the values that differ.

## Message

```text
use testify/require instead of testing.Fatal
```

These calls are reported: `t.Fatal`, `t.Fatalf`, and `t.FailNow`.

## Repair

1. Replace the `testing` call with the testify call, and add the import.
1. Prefer a specific assertion, such as `require.Equal` or `require.NoError`, because it prints the values that differ.

`require` stops the test, the same as `t.Fatal`.

## Validate

Re-run only this analyzer: `constable -testify ./...`
Narrow `./...` to the packages that you changed when you know them.
