# pure/spawns-goroutine

A `//constable:pure` function starts a goroutine with a `go` statement.

## Message

```text
//constable:pure function spawns goroutine
```

## Repair

1. Move the `go` statement to the caller, and return the value that the goroutine works on.
1. Delete the directive when the function must start the goroutine.

The function body no longer has an observable effect when the caller owns the goroutine.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
