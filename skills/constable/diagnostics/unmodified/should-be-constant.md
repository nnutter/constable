# unmodified/should-be-constant

A variable declared with `var` is never modified after its initialization, and its initializer is a constant expression, so `const` can replace `var`.

## Message

```text
variable answer is never modified and should be a constant
```

## Repair

Run the fix,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix replaces `var` with `const` for the reported variable.

Change the declaration by hand when the fix skips it.
The fix skips a grouped `var` declaration unless every variable in the declaration can become a constant.
Exported package-level variables are not reported, because another package may assign to them.

## Suppression

A variable that must stay `var` can be suppressed with a `//nolint:unmodified` comment on its declaration, or above the declaration block to suppress every variable in it.
A bare `//nolint` does not suppress this code; the comment must name `unmodified`.

## Validate

Re-run only this analyzer: `constable -unmodified ./...`
Narrow `./...` to the packages that you changed when you know them.
