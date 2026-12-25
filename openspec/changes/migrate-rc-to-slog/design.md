## Context

`rc.Run` runs in-process during bootstrap, after `Init.Run` has installed the
text handler, so `slog.Default()` is already correct there. `enterchroot`
configures its own text handler at the top of `Enter`/`Mount`, but its rlimit
warning at `enter.go:70` uses `log.Printf` and may execute before that handler
is set, in which case the default `slog` handler output is acceptable.

## Decisions

- Use package-level `slog` functions, not a passed logger; matches the rest of
  the codebase.
- Keep messages and semantics, change only the mechanism; do not alter control
  flow (`log.Printf` never exits).
- Lint guard: prefer `forbidigo` or `depguard` (already in the golangci-lint
  v2 ecosystem) scoped to non-test files, so tests may keep using `log` if they
  want.

## Risks

- Tests that capture `log` output (AST-based `rc_test.go` checks) may need
  updating; the existing AST test already inspects `doHotplug`, so extend it.
