## Why

Loading kernel modules for cold-plug devices (`rc.hotplug.modaliases`) is the
single reason the QEMU integration guests are slow and intermittently exceed
their 600s timeout. Phase tracing from three CI runs on the
`diagnose-qemu-slow-boot` branch shows that step taking 171s (live), 451s
(disk) and 585s (MBR) of a 177–590s boot, while every other init phase
together takes under 6s. This is the root cause of the flaky
`qemu-integration-disk-mbr` job, and it is not specific to QEMU: the cost is
algorithmic, so slow devices or large module trees make real boots slower too.

Cause: `modalias.Load` calls `modprobe.Load(name)` from `pault.ag/go/modprobe`
once per device alias. For every alias that does not resolve to a module file
by name — the common case for unmatched aliases — that library walks the whole
`/lib/modules/<kernel>` tree and then, as a fallback, opens every module and
parses its ELF header to build a name map (`generateMap`). The work is
repeated for each alias: devices × modules. `Lookup` additionally scans every
alias pattern with `path.Match` for each device and returns the first match in
random map order.

## What Changes

- Resolve modules from a table built once per boot instead of once per alias.
  Recommended: use u-root's `pkg/kmodule` `Prober` (already a dependency,
  built once from `modules.dep`) and drop `pault.ag/go/modprobe`.
- Make alias matching deterministic and cheaper (stable pattern order or an
  index) so the same device always selects the same module.
- Keep ignoring "not in the module directory" results, but make them cheap.
- Add a regression guard so the cost cannot silently return: a unit test that
  counts how many times the module directory is scanned, and the existing
  phase timing from the QEMU jobs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `early-boot-runtime`: `Module loading by modalias` gains a requirement that
  module resolution cost is independent of the number of device aliases.

## Impact

`internal/modalias`, `internal/cli/rc` (`modaliases`), `go.mod`
(possibly removing `pault.ag/go/modprobe`), and
`openspec/specs/early-boot-runtime/spec.md`. Which modules load, and in what
order, must not change for aliases that resolve to a module. Expect the QEMU
jobs to finish in about the time of the rest of init (a few seconds of
modaliases instead of minutes).
