## Why

Dead code reachable only through dependencies bloats the static binary and
widens the attack surface of a boot-critical component. The Go linker prunes
unreachable functions only if no reflection-based method lookup keeps them
alive; `whydeadcode` (<https://github.com/aarzilli/whydeadcode>) reports which
code paths defeat that pruning. The one-off `deadcode` cleanup (#41) removed
unreferenced functions, but nothing checks the linker-level problem.

## What Changes

- Run `whydeadcode` against the built binary and review the findings.
- Fix findings that are in this module (remove the reflection/`text/template`
  or similar trigger, or restructure imports); record findings caused by
  third-party dependencies and decide per case (replace, accept, or upstream).
- Add a `make` target documenting how to rerun the analysis. Wire it into CI
  only if the signal is stable and actionable.

No requirement-level behaviour changes, so there are no spec deltas
(`skip_specs: true`).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- Possibly small source changes in `internal/` and `main.go`; possibly
  `Makefile` and `.circleci/config.yml`.
- Binary size may shrink. Behaviour must be unchanged (`make test`, `make e2e`).
