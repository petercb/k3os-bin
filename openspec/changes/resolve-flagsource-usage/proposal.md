## Why

`internal/flagsource` (the u-root `uinit.flags` pattern: cmdline + flags file +
environment merged into one argument slice) is fully implemented and tested but
has no production importer. It is either unfinished wiring or dead code, and
the cloud-config flags reader in `internal/config` is a separate implementation
with a different file format, so the project carries two overlapping concepts.

## What Changes

- Decide between wiring `flagsource` into a real consumer or deleting it
  (see design.md; the draft recommends deleting).
- If deleted: remove `internal/flagsource/` and the `Flag sources` requirement
  from the `cmdline-and-flags` spec.
- If wired: add the consumer, then keep the spec requirement and add the
  consumer's behaviour to it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cmdline-and-flags`: the `Flag sources` requirement is removed (recommended
  option) or extended (wire-up option).

## Impact

`internal/flagsource/`, `openspec/specs/cmdline-and-flags/spec.md`, possibly
`go.mod` if the package is the only user of a dependency (e.g. the shlex
library) — run `go mod tidy`.
