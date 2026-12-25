## Why

The K3OS distribution wants to support RISC-V boards. The `k3os` binary is
only released for `linux/amd64` and `linux/arm64`, so there is no riscv64
artifact to ship in a riscv64 rootfs.

## What Changes

- Add `riscv64` to the `goarch` list of the `linux` build in `.goreleaser.yaml`.
- Verify the whole module cross-compiles with `GOOS=linux GOARCH=riscv64
  CGO_ENABLED=0` (including the `u-root`, `go-blockdevice` and `modprobe`
  dependencies, and the `//go:build linux` files in `internal/mount`,
  `internal/iface/osimpl` and `internal/boot`).
- Add a build-only riscv64 cross-compile check to CI (no runtime test; the QEMU
  integration tests stay amd64-only).

No requirement-level behaviour changes, so there are no spec deltas
(`skip_specs: true`).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- `.goreleaser.yaml`, `.circleci/config.yml` (and `Makefile` if a
  cross-compile target is added).
- Release archives gain a `k3os_linux_riscv64.tar.gz`.
- Any architecture-specific code or dependency that fails to build on riscv64
  must be fixed or guarded as part of this change.
