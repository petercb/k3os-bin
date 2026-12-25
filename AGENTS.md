# AGENTS.md

Guidance for AI coding agents (Claude Code, Codex, Copilot, Kiro, etc.) working in this repository.

## What this is

`k3os-bin` builds the single static `k3os` binary used by the [K3OS](https://github.com/petercb/k3os) distribution
(`linux/amd64`, `linux/arm64`). Kernel, rootfs, image assembly and k3s itself are out of scope (separate repos).
The binary is Linux-only, built with `CGO_ENABLED=0`, `-tags static_build`, and most code paths need root.

## Spec-driven workflow (OpenSpec)

- `openspec/specs/` — what the system currently does, one capability per directory. Read the relevant spec before
  changing behaviour.
- `openspec/changes/` — in-flight work (`proposal.md`, `design.md`, `tasks.md`, delta specs). Start non-trivial work
  with a change (the `openspec-propose` skill), implement from its `tasks.md`, then archive it.
- Behaviour-neutral work (tooling, refactors) uses `skip_specs: true` in the change's `.openspec.yaml`.
- Check progress with `openspec list` / `openspec status --change <name>`; validate with `openspec validate`.
- Background docs live in `docs/` (`PRD.md`, `technical.md`, `unit_testing_guideline.md`, `architecture.mermaid`).
  There is no status/task file: git history and OpenSpec changes are the record.

## Commands

```bash
make build        # CGO_ENABLED=0 go build -o k3os .
make test         # go test -race -covermode=atomic -failfast ./...
make lint         # golangci-lint run ./...   (config has `fix: true`, so it rewrites files)
make e2e          # Docker-based CLI smoke tests (e2e/, build tag `e2e`)
make qemu-integration            # boot test in QEMU (also: qemu-integration-disk, qemu-integration-disk-mbr)
go test -run TestName ./internal/config/...    # single test
```

**Run tests on Linux.** Many packages use Linux-only syscalls (`//go:build linux`); on macOS `go test ./...` will not
build everything and `GOOS=linux` only cross-compiles. Use Docker with the `golang:1` image (tracks `go.mod`; do not pin
an old tag):

```bash
docker run --rm -v "$(pwd)":/app -w /app golang:1 go test -race -covermode=atomic -failfast ./...
# sysctl/module integration tests under internal/iface/osimpl need --privileged
```

On macOS, `golangci-lint run ./...` reports typecheck errors from `pault.ag/go/modprobe` (Linux-only syscalls); lint
scoped packages or run inside Docker. Pre-commit (`.pre-commit-config.yaml`) runs yamlfmt, yamllint, markdownlint,
`go mod tidy` and CircleCI validation — a `go mod tidy` change can land via the hook, so check `git status` before a
"remove dependency" commit.

## Architecture

Everything is under `internal/`; `main.go` is the entry point.

- **Multi-personality binary.** `main.go` registers `/init`, `/sbin/init` and `enter-root` with `moby/sys/reexec`.
  Registration keys must be **full `argv[0]` strings** (reexec does not strip directories). Anything else falls
  through to the `urfave/cli/v3` app in `internal/cli/` (`rc`, `config`, `install`, `upgrade`); a binary invoked via a
  symlink named after a subcommand dispatches to that subcommand.
- **Boot flow (`internal/boot/`).** `/init` first relocates the root (`transferroot`, `enterchroot`: squashfs + loop
  device + `pivot_root`), then re-execs inside the chroot where `boot.Init` runs: bootstrap → mode detection → mode
  handler (`boot/modes`: live, local, disk, shell/install) → finalize → exec `/sbin/init` (OpenRC). Any phase failure
  drops to a rescue shell. This replaced the shell scripts from the original k3OS `overlay/`.
- **OS boundary (`internal/iface`, `iface/osimpl`).** Mounter, FileSystem, CommandRunner, ModuleLoader, SysctlApplier,
  BlockProber, CmdlineParser, etc. are interfaces with real Linux implementations in `osimpl`. Packages take these as
  injected dependencies, which is what makes the boot and `cc` code unit-testable with hand-written/testify mocks.
- **Config (`internal/config`, `internal/cc`).** Cloud-config is merged from system YAML → local YAML → `config.d/` →
  data sources → kernel cmdline (`k3os.*`), decoded with `mapstructure/v2` (fuzzy key matching) and merged with
  `mergo`. `cc` composes phase chains (`InitApply`, `BootApply`, `InstallApply`, `RunApply`) of appliers that collect
  errors rather than failing fast.
- **Early-boot runtime (`internal/cli/rc`, `namespace`, `mount`).** Mounts are declared as data (`namespace`) and
  tracked in a `mount.Pool` for reverse-order teardown. Cgroup v2 only. Devices/symlinks come from pure-Go
  `devpopulate` (no mdev), disks from `diskutil` (GPT + MBR grow) and `go-blockdevice`, loopback via u-root `libinit`.
- **Upgrades.** `internal/system` maintains `current`/`previous` symlinks under `/k3os/system/<component>/`.

For anything deeper, read the matching spec in `openspec/specs/`.

## Conventions and gotchas

- Formatting/linting: `gofumpt` + `goimports`; linters in `.golangci.yaml` (incl. `govet shadow`, `testifylint`).
- Errors: `fmt.Errorf("...: %w", err)`; no `pkg/errors`. Logging: `log/slog` only.
- Tests are co-located `*_test.go`, table-driven, `testify` assert/require; mocks live in `*_mock_test.go`;
  fixtures in `testdata/`. Follow TDD (red → green → refactor). See `docs/unit_testing_guideline.md`.
- Make hard-coded `/proc`/`/sys` paths testable by hoisting them into package-level `var`s that tests override
  (restore with `t.Cleanup`).
- Boot ordering: `/proc` is not mounted until `Bootstrap.SetupEtc()`; do not read `/proc/cmdline` (e.g. `k3os.debug`)
  before bootstrap has run.
- Early-boot logging: install the `slog.NewTextHandler` unconditionally at the start of `Init.Run()` with a shared
  `slog.LevelVar`; lower the level later rather than swapping handlers.
- Don't write system-generated state (hostname, machine-id) into `config.yaml`; persist it under
  `/var/lib/rancher/k3os/` and read it as a fallback in the applier.
- Docker Desktop's LinuxKit kernel has no loadable modules (`/proc/modules` empty): module-related integration tests
  must `t.Skip` in that case.
- `config.yaml` format must stay backward compatible.
- Commits follow Conventional Commits (`feat`, `fix`, `test`, `docs`, `chore`, `refactor`, `build(deps)`); release is
  automated by go-semantic-release + GoReleaser from `master` (single long-lived branch, feature branches off it).
  CI is CircleCI (`.circleci/config.yml`).
