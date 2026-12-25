## Why

`internal/cli/rc/rc.go` (12 calls) and `internal/enterchroot/enter.go` (1 call,
`log.Printf("Failed to set rlimit ...")`) still use the stdlib `log` package.
After `Init.Run` installs the `slog` text handler, these lines come out in a
different format (`2026/01/01 INFO: ...` versus `time=... level=...`), carry
hand-written level prefixes, and cannot be filtered by level or `k3os.debug`.
The logging spec currently tolerates this with a "MAY use the standard `log`
package" clause.

## What Changes

- Replace every stdlib `log` call in `rc.go` and `enter.go` with the matching
  `slog` call and structured attributes (`slog.Warn("cannot write file",
  "path", path, "error", err)`), choosing levels deliberately: existing
  `ERROR`-prefixed messages become `Error`, "cannot ..."/"Failed to ..."
  become `Warn` unless boot cannot continue.
- Remove the `log` imports and tighten the logging spec.
- Add a guard (golangci-lint `depguard`/`forbidigo` rule, or a simple
  AST test) forbidding the stdlib `log` import in production code.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `logging`: `slog everywhere` loses the stdlib-`log` allowance.

## Impact

`internal/cli/rc/rc.go`, `internal/enterchroot/enter.go`, `.golangci.yaml`,
`openspec/specs/logging/spec.md`. Log text changes; nothing parses it
(QEMU verifier reads structured JSON, not rc log lines — confirm with grep
before merging).
