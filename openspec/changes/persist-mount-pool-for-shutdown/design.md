## Context

- `rc.MountPool = mount.NewPool(mount.Unmount)` is filled by
  `namespace.ApplyTracked` in `doMounts`.
- `rc.Run` is invoked by `bootstrap` in-process (`RCRunner: rc.Run`, main.go).
- `boot.Init.Run` ends with `ExecFunc("/sbin/init", ...)` which is
  `syscall.Exec`; process memory, including the pool, is gone afterwards.
- The code comment says a "single shutdown hook" should consume the pool, but
  no such hook exists in this repository, and K3OS uses OpenRC for shutdown.

## Options (OPEN — needs owner input)

| Option | Notes |
|--------|-------|
| A. Persist + teardown subcommand (recommended) | Pool writes its entries to a file under `/run/k3os`; `k3os` gets a hidden subcommand that replays them in reverse. Requires an OpenRC shutdown script in the K3OS rootfs repo to call it. |
| B. Remove the pool | Delete `mount.Pool`, `ApplyTracked`, `Trackable` and the spec requirement; OpenRC and the kernel already unmount at shutdown. Simplest, but discards the stated goal of graceful ordered teardown. |

Questions for the owner: is ordered teardown actually needed (busy-device or
data-loss problems seen in practice)? Is the rootfs repo willing to add the
shutdown hook?

## Design notes for option A

- Serialise `mount.Point` (target is enough for unmounting; keep source/fstype
  for diagnostics). Write atomically (temp file + rename).
- Teardown unmounts with `MNT_DETACH` fallback and reports joined errors but
  never blocks shutdown.
- Interfaces: reuse `iface.Unmounter` / `iface.TrackedMounter`; mock them in
  tests.
