# testifylint/misuse

A test misuses testify, for example with reversed expected and actual values.

## Message

```text
expected-actual: need to reverse actual and expected values
```

The message starts with the name of the check that fails, such as `expected-actual`, `formatter`, or `require-error`, and then states the misuse.
Follow the message.

## Repair

1. Change the call in the way that the message describes.
1. Apply the suggested fix with `constable -fix`, when the diagnostic offers one.

testifylint comes from another module, and its flags keep the analyzer name as a prefix.
Run `constable -flags` for the list, for example `-testifylint.disable-all`.

## Validate

Re-run only this analyzer: `constable -testifylint ./...`
Narrow `./...` to the packages that you changed when you know them.
