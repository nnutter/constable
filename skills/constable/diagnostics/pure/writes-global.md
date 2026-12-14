# pure/writes-global

A `//constable:pure` function writes to a package-level variable.

## Message

```text
//constable:pure function writes global counter
```

The message names the global.
These writes count: `counter++`, `globalMap["x"] = 1`, `delete(globalMap, "x")`, and the same writes through an alias that a local variable holds.

## Repair

1. Move the state to the caller.
   Return the new value, or take the old value as a parameter.
1. Delete the directive when the function must keep the state.

A read of a global is allowed, such as `return counter`, because a read by itself does not change state.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
