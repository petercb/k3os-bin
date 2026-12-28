## Context

Measured with the `K3OS_PHASE` markers (change `diagnose-qemu-slow-boot`),
guest uptime in seconds:

| Job | `rc.hotplug.modaliases` | rest of `init.bootstrap` |
|-----|-------------------------|--------------------------|
| live | 170.9 | 0.3 |
| disk (first pass) | 450.9 | 0.3 |
| MBR | 584.7 | 0.3 |

The disk job's second pass (after `pivot_root` into the disk root, which has no
`/lib/modules`) takes 0.04s because `modalias.Init` fails fast.

Code path: `internal/cli/rc/rc.go: modaliases` →
`modalias.ModuleAliases.Load(alias)` → `Lookup` (iterates the whole alias map
with `path.Match`, random order, first hit wins) → `modprobe.Load(name)` →
`ResolveName` (`filepath.WalkDir` over `/lib/modules/<kernel>`; on a miss,
`generateMap()` opens and ELF-parses every module) → `Dependencies` (re-reads
`modules.dep`). The test initramfs ships 53 module files; run-to-run variance
(130s vs 500s) is consistent with CPU-bound work on a TCG guest whose speed
depends on the CI host.

## Options (OPEN — needs owner input)

| Option | Notes |
|--------|-------|
| A. u-root `kmodule.Prober` (recommended) | Already a dependency (`u-root v0.16.0`). `NewProber` builds the dependency map once from `modules.dep`; `Probe(name, params)` is a map lookup plus `finit_module` in dependency order, with built-in/loaded-module handling. Lets us delete `pault.ag/go/modprobe`. Need to check name normalisation (`-` vs `_`) and that "module not found" is distinguishable from real load errors. |
| B. Keep modprobe, cache its map | `pault.ag/go/modprobe` exposes no way to reuse the map it builds, so this means vendoring or forking. Not recommended. |
| C. Pre-filter aliases ourselves | Resolve `alias → module name` first, skip aliases that match nothing, and only call into the library for modules known to exist. Smaller change but keeps the per-call tree walk for every hit. |

Alias matching: replace the map-order scan with a deterministic structure
(sorted patterns, or split into a literal-prefix index) so a device always
resolves to the same module.

## Risks

- Behaviour change in which module wins when several aliases match a device.
  Today the winner is random, so any deterministic rule is an improvement, but
  check the QEMU jobs still load the virtio/ext4 drivers they depend on
  (`devpopulate` runs right after and needs the block devices).
- Real boots (production kernel and module set) are slower than they should be
  for the same reason; measure the production module count before and after if
  possible.

## Decision log

Not yet decided.
