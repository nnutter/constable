# nonmutating/mutates-caller-state

A `//constable:nonmutating` function writes to data that the caller owns.

Put the exact directive immediately before the declaration, with no space between `//` and `constable:`.
The directive applies to functions and methods only.

## Messages

```text
//constable:nonmutating function mutates pointer parameter p
//constable:nonmutating function mutates parameter s
//constable:nonmutating function deletes from map parameter m
//constable:nonmutating method mutates receiver r
```

The message names the origin: `pointer parameter` for a write through a pointer, `parameter` for a slice, a map, or another reference, `receiver` for a method receiver, and `deletes` for `delete` on a map.

## Repair

Do the steps in this order.

1. Stop the write.
   Copy the data and write to the copy, or return a new value for the caller to assign.
1. Delete the directive when the function must change caller-visible state, because the contract is wrong for that function.

`p = nil` on its own reports nothing, but the caller's data still changes when the code also writes through `p`.
Do not hide a diagnostic by assigning a new value to the parameter.
Prefer the copy or the new value.

## The mutations that count

- A write through a pointer parameter or a pointer receiver, such as `*p = 1`.
- A write to a slice element, a map entry, or a field that the parameter reaches.
- `delete` on a map parameter.
- A write to a reference-like field of a value receiver, such as a slice field.
- The same writes through an alias that a local variable holds.
- A nested reference, such as a write to an element of a slice of slices.

These writes are allowed:

- A new value for the parameter itself, such as `p = nil`.
- A write to a local variable, or to memory that the function allocates.
- A scalar field write on a value receiver, because that field belongs to the receiver copy.

## Limits

The check finds direct writes in one function body: assignment, `++`, `--`, index writes, field writes, and `delete`.
It does not model a call to a helper function, a write through `append`, or an indirect path such as an interface method or a function value.
When a run is clean, inspect the implementation before you claim that the function is fully non-mutating.

## Validate

Re-run only this analyzer: `constable -nonmutating ./...`
Narrow `./...` to the packages that you changed when you know them.
