## Why

`Bootstrapper.SetupConfig(mode)` skips the initrd cloud-config run when
`mode == "local"`, and the spec says so, but the branch can never execute:
`main.go` never sets `Bootstrapper.Mode`, and even if it did, `boot.Init.Run`
runs bootstrap *before* mode detection, so the mode is unknown at that point.
In practice `k3os config --initrd` always runs during bootstrap. The code,
the unit test and the spec describe behaviour the binary does not have.

## What Changes

- Resolve the mismatch (see design.md). The draft assumes the least risky
  option: keep today's runtime behaviour, delete the dead branch, the `Mode`
  field and the parameter, and correct the spec.
- If the owner confirms local mode must skip initrd config, a different change
  (reordering mode detection before the config step) is needed instead.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `boot-init-sequence`: `Initrd config application in bootstrap` no longer
  claims a local-mode exception.

## Impact

`internal/boot/bootstrap/bootstrap.go` and its tests, and
`openspec/specs/boot-init-sequence/spec.md`. No change to runtime behaviour
under option A.
