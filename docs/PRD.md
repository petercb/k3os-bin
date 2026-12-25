# Product Requirements Document — k3os-bin

## Product Vision

`k3os-bin` produces the core `k3os` binary used by the [K3OS](https://github.com/petercb/k3os) Linux distribution. This single, statically-linked binary is the init program, configuration applier, upgrade orchestrator and run-control manager. A multi-personality design (via `reexec`) gives K3OS a minimal, container-optimized footprint that "boots to k3s so you don't have to."

The early-userspace init sequence, previously shell scripts, is now implemented in Go (`internal/boot`). Current work focuses on keeping the codebase maintainable and tested, plus a small number of enhancements.

Detailed behavioural requirements are maintained as OpenSpec specs in `openspec/specs/`; in-flight work is tracked in `openspec/changes/`. This PRD states scope and intent only. Engineering conventions are in [technical.md](technical.md).

---

## Goals & Success Criteria

| # | Goal | Status / Success Criteria |
|---|------|---------------------------|
| 1 | Modern dependencies | Done: current Go, `urfave/cli/v3`, `moby/sys/reexec`, `slog`, stdlib errors; legacy `rancher/mapper`, logrus and `pkg/errors` removed. Dependabot keeps them current. |
| 2 | Test coverage | Unit tests across `internal/` with interface-based fakes for OS-dependent code, Docker e2e tests and QEMU integration tests |
| 3 | Development workflow | CI runs tests, lint, e2e and QEMU integration on every push; semantic release on `master` |
| 4 | Backward compatibility | Existing `config.yaml` schemas continue to work without migration |
| 5 | Future architectures | Add `linux/riscv64` (open: `add-riscv64-build`) |
| 6 | Documentation | Accurate PRD, technical spec, architecture diagram, testing guidelines, OpenSpec specs |

---

## User Personas

| Persona | Description |
|---------|-------------|
| **Distribution Maintainer** (primary) | Builds and maintains K3OS; develops and tests this binary |
| **K3OS End User** | Configures K3OS via `config.yaml` and uses the `k3os` CLI |
| **CI/CD System** | Builds, tests and releases the binary |

---

## User Flow

```text
Boot (init mode):
BIOS/UEFI -> kernel -> /init or /sbin/init -> transferroot -> enterchroot
          -> Go init sequence (internal/boot) -> hand-off to /sbin/init

CLI (user mode):
k3os <cmd> (or symlink) -> rc | config | install | upgrade
```

1. **Boot (init)**: The kernel starts the binary as `/init` (live) or `/sbin/init` (local). It relocates the root filesystem from ramfs/tmpfs, mounts the squashfs image and overlay, pivots into the chroot, then runs the Go init sequence: mounts, device population, mode handling (live/local/disk), config application, finalization, and hand-off to the init system.
2. **Run control (`k3os rc`)**: Mounts essential filesystems (proc, sys, dev, cgroup v2), populates device nodes and `/dev/disk/by-label` symlinks, sets the hardware clock, brings up loopback, sets the hostname and writes resolv.conf.
3. **Configuration (`k3os config`)**: Reads and merges `config.yaml` from system, local, `config.d`, cloud-config data sources and kernel cmdline, then applies it in phases (`--initrd`, `--boot`, `--install`) or dumps it (`--dump`, `--dump-json`).
4. **Installation (`k3os install`)**: Interactive wizard for installing K3OS to disk (hidden in "local" mode).
5. **Upgrade (`k3os upgrade`)**: Copies upgraded components from a source directory, managing `current`/`previous` version symlinks, with optional remount, sync and reboot.

---

## Features

| Feature | Status |
|---------|--------|
| Multi-personality binary (init, enter-root, CLI) via `reexec` | Implemented |
| Go init sequence (`internal/boot`, ported from shell) | Implemented |
| Run control (`rc`) | Implemented |
| Cloud-config applier phases (init, boot, install, run) | Implemented |
| Multi-source config merging | Implemented |
| Component-based OS upgrade with rollback symlinks | Implemented |
| Interactive installer, including GPT and MBR partition grow | Implemented |
| Kernel module loading and modalias matching | Implemented |
| Pure-Go shadow password handling, `/dev` population, loop devices | Implemented |
| Dependabot dependency updates | Implemented |
| Add `linux/riscv64` to GoReleaser matrix | Open (`openspec/changes/add-riscv64-build`) |
| Integrate `whydeadcode` analysis | Open (`openspec/changes/integrate-whydeadcode`) |

Testing layers: unit tests (see [unit_testing_guideline.md](unit_testing_guideline.md)), Docker e2e (`make e2e`), QEMU integration (`make qemu-integration*`).

---

## Out of Scope

- Kernel build, root filesystem assembly and distribution image build (separate repositories)
- Building k3s itself (K3OS installs and configures it)

---

## Constraints & Assumptions

| Constraint | Detail |
|-----------|--------|
| Static binary | `CGO_ENABLED=0` and `-extldflags -static` |
| Linux only | `linux/amd64` and `linux/arm64`; `linux/riscv64` planned |
| Root required | Most subcommands need root |
| Config compatibility | Existing `config.yaml` schema remains backward-compatible |
| Branching | `master` plus short-lived feature branches |
| CI/CD | CircleCI with `go-semantic-release` and GoReleaser |
| License | Apache-2.0 |

---

## Acceptance Criteria

1. Existing functionality continues to work unchanged
2. CI passes: unit tests, lint, e2e, QEMU integration, release build for all target architectures
3. Dependencies stay current without breaking backward compatibility
4. Docs and OpenSpec specs accurately reflect the code

---

## Metrics

| Metric | Target |
|--------|--------|
| CI pass rate | At least 95% on `master` |
| Open lint issues | 0 on `master` |
