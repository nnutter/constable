# sumtype/missing-cases

A type switch over a sum type omits a variant.

## Message

```text
missing cases for Square
```

## Repair

1. Add the case for the variant, and decide what the code must do with it.
1. Add a `default` clause when the code must handle an unknown variant.
   A non-panicking `default` satisfies exhaustiveness by default, because `-sumtype.default-signifies-exhaustive` is on.

The interface that marks the sum type carries the `//sumtype:decl` directive, and the switch must cover every variant.
sumtype comes from another module, and its flags keep the analyzer name as a prefix.
Run `constable -flags` for the list.

## Validate

Re-run only this analyzer: `constable -sumtype ./...`
Narrow `./...` to the packages that you changed when you know them.
