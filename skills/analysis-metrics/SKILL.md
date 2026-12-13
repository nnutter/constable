---
name: analysis-metrics
description: Implement local JSONL run metrics for static analysis tools using the shared analysis-metrics schema, file location, and opt-out controls.
---

# Analysis Metrics

Use this specification when adding local run metrics to a static analysis tool so that all tools append compatible records to one shared JSONL log.

## File Location and Opt-Out Controls

Metrics recording is enabled by default and appends one JSON object per line to a shared JSONL file.

Resolve whether and where to write in this exact precedence order:

1. **CLI flag `-no-metrics`** (or `--no-metrics` for tools using POSIX long flags): disables metrics for the invocation.
1. **`ANALYSIS_METRICS_DISABLE` environment variable**: any non-empty value other than `"0"` or `"false"` (case-insensitive, trimmed) disables metrics.
1. **`ANALYSIS_METRICS_PATH` environment variable**: when non-empty, overrides the output file path.
1. **`$XDG_STATE_HOME/analysis-metrics/events.jsonl`**: used when `XDG_STATE_HOME` is non-empty.
1. **`~/.local/state/analysis-metrics/events.jsonl`**: fallback using the user's home directory.
   If the home directory cannot be resolved, skip writing.

### Invocation Context (`ANALYSIS_CONTEXT`)

Set the `context` field in this precedence order:

1. `ANALYSIS_CONTEXT` environment variable when non-empty (for example `agent`).
1. `"ci"` when `CI` or `GITHUB_ACTIONS` is non-empty.
1. `"hook"` when `GIT_INDEX_FILE` is non-empty (set by Git during hooks such as `pre-commit`).
1. `"manual"` otherwise.

## JSONL Schema (`schema_version: 1`)

Each line is one UTF-8 JSON object with no embedded newlines, terminated by `\n`.

### Top-Level Fields

| Field | Type | Description |
| --- | --- | --- |
| `schema_version` | integer | Always `1` for this schema. |
| `ts` | string | RFC 3339 UTC timestamp when the run started. |
| `tool` | string | Tool name (for example `"constable"`). |
| `version` | string | Tool version string, or `"devel"` if unset. |
| `repo` | string | Repository or module identifier (for Go, sorted comma-joined main module paths; fallback to base name of working directory). |
| `context` | string | Invocation context (`"manual"`, `"hook"`, `"ci"`, `"agent"`, or custom `ANALYSIS_CONTEXT`). |
| `mode` | string | Run mode: `"check"`, `"fix"`, `"fix-diff"`, or `"fix-commits"`. |
| `exit_code` | integer | Process exit code returned by the tool. |
| `duration_ms` | integer | Total wall-clock duration of the run in milliseconds. |
| `load_duration_ms` | integer | Time spent loading/parsing inputs in milliseconds (`0` if not applicable). |
| `analyze_duration_ms` | integer | Wall-clock time spent running analyzers in milliseconds. |
| `packages` | integer | Count of top-level packages or analysis units checked. |
| `fix_passes` | integer | Number of fix passes executed (`0` in check mode). |
| `files_fixed` | integer | Number of files modified on disk (`0` in check or dry-run/diff mode). |
| `analyzers` | object | Map from analyzer/rule name to per-analyzer stats. Always present (`{}` when empty). |

### Per-Analyzer Fields (`analyzers.<name>`)

Include an entry for every enabled top-level analyzer, even when all counts are `0`, so clean runs capture cost-vs-signal accurately.

| Field | Type | Description |
| --- | --- | --- |
| `duration_ms` | integer | Cumulative time spent in this analyzer across packages and passes in milliseconds. Attribute internal prerequisite steps to a top-level analyzer only when it is their sole dependent; do not double-count shared prerequisites. |
| `diagnostics` | integer | Deduplicated diagnostics remaining at the end of the run (reported to the user). |
| `suggested_fixes` | integer | Deduplicated remaining diagnostics that include a suggested fix. |
| `fixed` | integer | Deduplicated diagnostics fixed by this analyzer when fixes were actually written to disk (`0` in check, diff, or failed-write runs). |
| `errors` | integer | Number of analyzer execution errors. |

### Example Record

```json
{"schema_version":1,"ts":"2026-12-10T18:20:00Z","tool":"constable","version":"v0.12.0","repo":"github.com/nnutter/constable","context":"hook","mode":"check","exit_code":0,"duration_ms":842,"load_duration_ms":210,"analyze_duration_ms":615,"packages":19,"fix_passes":0,"files_fixed":0,"analyzers":{"lean":{"duration_ms":12,"diagnostics":0,"suggested_fixes":0,"fixed":0,"errors":0},"nilaway":{"duration_ms":540,"diagnostics":0,"suggested_fixes":0,"fixed":0,"errors":0}}}
```

## Writing and Failure Handling

- Create parent directories with mode `0750` if they do not exist.
- Open the target file with `O_CREATE | O_WRONLY | O_APPEND` (mode `0600`) and write the serialized JSON line plus `\n` in a single `write` call so concurrent tool runs do not interleave on local POSIX filesystems.
- Recording metrics is strictly best-effort: never change the tool's exit code or write to `stdout` (which may carry structured output such as `-json`).
- When a write fails, print one line on `stderr` that names itself a warning, for example `constable: warning: analysis metrics not recorded: <cause>`.
  The cause is the operating system error, which already names the operation, the path, and the reason.
  Do not repeat the path.
  Do not use the `file:line:col:` shape of a lint diagnostic: hook runners and agents read that shape as a failing check and report the whole step as an error even when the tool succeeded.

## Test Isolation

- Set `ANALYSIS_METRICS_DISABLE=1` in CLI and integration test helpers so test runs do not append fake records to the developer's `~/.local/state/analysis-metrics/events.jsonl`.
- In tests that specifically verify metrics, point `XDG_STATE_HOME` or `ANALYSIS_METRICS_PATH` at a temporary directory and clear `ANALYSIS_METRICS_DISABLE`.

## Querying with DuckDB

```sql
SELECT
  tool,
  key AS analyzer,
  count(*) AS runs,
  sum(value.diagnostics) AS diagnostics,
  sum(value.fixed) AS fixed,
  avg(value.duration_ms) AS avg_ms
FROM read_json_auto('~/.local/state/analysis-metrics/events.jsonl'),
     unnest(map_entries(analyzers))
GROUP BY tool, analyzer;
```
