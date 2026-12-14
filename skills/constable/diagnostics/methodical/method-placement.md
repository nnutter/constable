# methodical/method-placement

A method is not directly after the declaration of its type, or the methods of a type are not in name order.

## Messages

```text
method Read of type Buffer should be in same file as type definition
method Append of type Buffer should be sorted before method Read
method Len of type Buffer should be grouped with method Read
```

## Repair

Run the fix,

```sh
constable -fix -diff ./...   # read the change
constable -fix ./...         # write the change
```

The fix moves every method of the reported type directly after the type declaration.
It orders those methods by name, with a generic method after the non-generic methods.
It adds the imports that a moved method needs and removes the imports that the old file does not use.

Move a method by hand when the fix skips it.
The fix is conservative, because it must be sure that the result compiles and reads well.
It skips the move when the target file already binds a needed name to another package, or when the import block that it would edit holds comments.
It also skips a generated file, a file with build constraints or Go directives, a file with a build suffix in its name, a file that uses cgo, a file with comments that no declaration owns, and a declaration that does not start its own line.

## Validate

Re-run only this analyzer: `constable -methodical ./...`
Narrow `./...` to the packages that you changed when you know them.
