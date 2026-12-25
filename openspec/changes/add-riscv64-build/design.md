## Context

`.goreleaser.yaml` builds a single static binary (`CGO_ENABLED=0`,
`-tags static_build`) for `linux/{amd64,arm64}`. All code is pure Go, so
riscv64 should only be a matrix addition — the risk is a transitive dependency
with arch-specific syscalls or ioctl constants.

## Goals / Non-Goals

**Goals:** produce a `linux/riscv64` release binary; catch riscv64 build
breakage in CI.

**Non-Goals:** runtime/QEMU testing on riscv64; a riscv64 kernel or rootfs
(those live in the separate K3OS repositories).

## Decisions

- **Build-only CI check** via `GOOS=linux GOARCH=riscv64 CGO_ENABLED=0 go build ./...`
  (plus `go vet` if cheap). Rationale: cheapest signal; the QEMU harness
  downloads amd64-only kernel assets (`k3os-vmlinuz-amd64.img`).
- Reuse the existing GoReleaser build entry rather than a second build block,
  so ldflags/tags stay identical across arches.

## Risks / Trade-offs

- A dependency may not compile on riscv64 → fix by upgrading, or isolate behind
  build tags; if neither is possible, record the blocker and stop.
