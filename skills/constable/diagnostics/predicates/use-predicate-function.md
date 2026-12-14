# predicates/use-predicate-function

A compound conditional uses a variable operand, but a named predicate states the fact and gives the reader the rule.

## Message

```text
use predicate function instead of "b" in compound conditional
```

The quoted text is the operand to replace.
The first operand of a compound conditional always executes, so the check reports the remaining operands.

## Repair

1. Move the operand into a function that returns `bool`.
1. Call the function in its place, and give the function a name from the problem domain.

```go
func isB() bool { return b }

if a && isB() { // was: if a && b {
```

A variable does not satisfy the check.
Only a call does.
The check also covers `for` conditions, bool assignments such as `c := a && b`, negated variables, field and map access, and the tagless `switch` case lists.

## Validate

Re-run only this analyzer: `constable -predicates ./...`
Narrow `./...` to the packages that you changed when you know them.
