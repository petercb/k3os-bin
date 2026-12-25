## Why

Early-boot mounts are recorded in `rc.MountPool` so they can be unmounted in
reverse order, but nothing ever calls `UnmountAll`, and nothing could:
`rc.Run` executes in-process inside bootstrap, the init process then
`syscall.Exec`s `/sbin/init` (OpenRC), and the exec discards the in-memory
pool. The tracking added in the mount-pool work therefore has no effect.

## What Changes

- Decide how teardown should work (see design.md) and implement it, or remove
  the pool.
- Recommended: persist the recorded mounts (for example one line per mount in
  `/run/k3os/mounts`) at the end of `rc.Run`, and add a teardown entry point
  (a `k3os` subcommand callable from the OpenRC shutdown sequence) that reads
  the file and unmounts in reverse order.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `early-boot-runtime`: `Mount pool tracking` gains persistence and a teardown
  entry point (or is removed if the pool is dropped).

## Impact

`internal/mount/pool.go`, `internal/cli/rc/rc.go`, a new CLI subcommand in
`internal/cli/`, the K3OS rootfs shutdown scripts (separate repository), and
`openspec/specs/early-boot-runtime/spec.md`.
