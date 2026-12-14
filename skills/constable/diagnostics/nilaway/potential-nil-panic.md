# nilaway/potential-nil-panic

A nil value flows to a point that dereferences it.

## Message

```text
Potential nil panic detected. Observed nil flow from source to dereference point:
```

The lines after the first one name the nil flow, such as `example/a.go:12:7: unassigned variable p dereferenced`, so the report states where the nil value comes from.

## Repair

1. Remove the nil flow: check the value before you use it, return early, or initialize it where it is declared.
1. Suppress a report that the code cannot fix with a `//nolint:nilaway` comment on the reported statement.

NilAway reads every package that it loads by default, which costs seconds and gigabytes.
constable limits it to the main modules of the packages that it analyzes.
Set `-nilaway_config.include-pkgs=example.com/my/module` to choose the packages, or `-nilaway.include-all-pkgs` to analyze the dependencies and the standard library too.

## Validate

Re-run only this analyzer: `constable -nilaway ./...`
Narrow `./...` to the packages that you changed when you know them.
