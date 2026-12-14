# pure/mutates-caller-state

A `//constable:pure` function writes to data that the caller owns.

`//constable:pure` includes the non-mutating contract, so every write that `nonmutating/mutates-caller-state` forbids is a pure violation too.
Put the exact directive immediately before the declaration, with no space between `//` and `constable:`.

## Messages

```text
//constable:pure function mutates pointer parameter p
//constable:pure function mutates parameter s
//constable:pure function deletes from map parameter m
//constable:pure method mutates receiver r
```

The message names the origin in the same way as the non-mutating check.

## Repair

1. Return the new data instead of writing through the argument, or copy the data and write to the copy.
1. Delete the directive when the function must change caller-visible state.

## The mutations that count

- A write through a pointer parameter or a pointer receiver, such as `*p = 1`.
- A write to a slice element, a map entry, or a field that the parameter reaches.
- `delete` on a map parameter.
- A write to a reference-like field of a value receiver, such as a slice field.
- The same writes through an alias that a local variable holds.

A new value for the parameter itself, a write to a local variable, and a scalar field write on a value receiver are allowed.
A `panic` and its `recover` are allowed, because the panic is part of the function's own control flow.

## Limits

The pure check finds the effects in the pure contract in one function body.
It does not model a call to a helper function, so a pure function that calls an impure helper passes until the helper is also checked or the transitive effect is made explicit.
It does not check `net`, `io.Writer` implementations, reflection, `unsafe`, `cgo`, or assembly, and it does not prove that a function never blocks.
The analyzer recognizes only the `pure` directive.

When a run is clean, inspect the implementation before you claim that the function is fully pure.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
