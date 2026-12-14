# pure/calls-random

A `//constable:pure` function takes a random number.

## Message

```text
//constable:pure function calls rand.Intn
```

Every call from `math/rand` and `math/rand/v2` is reported.

## Repair

1. Pass the random source in as a parameter, such as a `*rand.Rand` or a `func() int`, so the caller chooses it.
1. Delete the directive when the function must draw its own random numbers.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
