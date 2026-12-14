# pure/calls-clock

A `//constable:pure` function reads the clock.

## Message

```text
//constable:pure function calls time.Now
```

The message names the call.
These calls are reported: `time.Now`, `time.Since`, `time.Until`, `time.Sleep`, `time.After`, `time.AfterFunc`, `time.Tick`, `time.NewTicker`, and `time.NewTimer`.

## Repair

1. Pass the time in as a `time.Time` parameter, so the caller reads the clock.
1. Delete the directive when the function must read the clock.

Pure construction stays allowed, such as `time.Date`.

## Validate

Re-run only this analyzer: `constable -pure ./...`
Narrow `./...` to the packages that you changed when you know them.
