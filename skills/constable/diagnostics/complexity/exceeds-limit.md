# complexity/exceeds-limit

A function has more branches than the limit allows, so the reader must hold too much at once.

## Message

```text
cyclomatic complexity 12 exceeds limit 10 (function Busy)
```

## Repair

1. Extract branches into smaller functions until the count is at or below the limit.
1. Extract a branch when you can give the new function a name from the problem domain, such as `isOverdue` or `hasOpenInvoice`.
1. Suppress this code for the function when the function is one coherent rule that you cannot divide, and say why in the change.

The name of the new function states the fact that the condition tests, so the reader sees the rule instead of the steps.
A name that only restates the steps, such as `checkFlagsAndReturnTwo`, does not help the reader.
When only that kind of name fits, the branch is not a good candidate for extraction; split the function somewhere else.

## Suppression

A function that must stay one rule can carry a `//nolint:complexity` comment on its declaration, and the change states why the rule cannot divide.
A bare `//nolint` does not suppress this code; the comment must name `complexity`.

The limit is a setting for the whole run, so `-complexity.limit` belongs to the repository owner.
Do not raise it to quiet one function.

## The count

The count starts at 1 and adds 1 for each `if`, `for`, `range`, `case`, and `select` clause, `&&`, and `||`.
A closure adds to the function that holds it, and a `default` clause counts.
The limit defaults to 10 and is set for the whole run with `-complexity.limit`.

## Validate

Re-run only this analyzer: `constable -complexity ./...`
Narrow `./...` to the packages that you changed when you know them.
