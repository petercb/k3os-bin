# Technical Specification — k3os-bin

## Overview

`k3os-bin` produces a single statically-linked Go binary (`k3os`) that serves several roles in the K3OS Linux distribution: init, run control, configuration applier, installer and upgrader. This document records engineering conventions and key design decisions.

Behavioural requirements live in OpenSpec: capability specs in `openspec/specs/`, in-flight work in `openspec/changes/`. This document does not duplicate them.

---

## Technology Stack

Versions are authoritative in `go.mod`; this table lists what each dependency is used for.

| Component | Technology |
|-----------|-----------|
| Language | Go (see `go` directive in `go.mod`) |
| CLI framework | `urfave/cli/v3` |
| YAML | `gopkg.in/yaml.v3` |
| Config decode | `go-viper/mapstructure/v2` |
| Config merge | `dario.cat/mergo` |
| Logging | `log/slog` (stdlib) |
| Multi-personality dispatch | `github.com/moby/sys/reexec` |
| Module loading | `pault.ag/go/modprobe` |
| File copy | `otiai10/copy` |
| Block device probing / GPT | `siderolabs/go-blockdevice/v2` (`blkid`) |
| MBR | `rekby/mbr` |
| Cmdline, network init, loop, RTC | `u-root/u-root` (`pkg/cmdline`, `pkg/libinit`, `pkg/mount/loop`, `pkg/rtc`, `pkg/shlex`) |
| Password hashing | `go-crypt/crypt` (see `internal/shadow`) |
| Loop devices | `internal/loopdev` (ioctls via `golang.org/x/sys/unix`) |
| Testing | `stretchr/testify` |
| Linting | `golangci-lint` v2 (`.golangci.yaml`) |
| Build / release | GoReleaser v2, `go-semantic-release` |
| CI | CircleCI (`.circleci/config.yml`) |
| Dependency updates | Dependabot (`.github/dependabot.yml`) |

---

## Design Principles

- **Single responsibility**: each `internal/` package owns one concern. `cc` orchestrates appliers and delegates to domain packages.
- **Dependency inversion**: OS-dependent operations (filesystem, commands, mounts, modules, sysctl, hostname, block probing, loop devices, partition growing, clock sync, cmdline parsing) are defined as small interfaces in `internal/iface`, with production implementations in `internal/iface/osimpl`. Consumers receive them via struct fields or parameters so tests can substitute fakes.
- **DRY**: shared path construction lives in `internal/system`; config reading/merging in `internal/config`.
- **KISS**: one binary, dispatched by `reexec`; each CLI subcommand is a self-contained function returning a `*cli.Command`.

---

## Directory Structure

```text
k3os-bin/
├── main.go                  # Entry point, reexec registration, init handoff
├── Makefile                 # build / test / lint / e2e / qemu-* targets
├── docs/                    # PRD, technical spec, architecture diagram, testing guide
├── openspec/                # specs/ (current behaviour), changes/ (in-flight work)
├── e2e/                     # Docker-based end-to-end tests
├── integration/qemu/        # QEMU boot integration tests (scripts + README)
└── internal/
    ├── boot/                # Init sequence (ported from shell scripts)
    │   ├── init.go          #   top-level orchestration
    │   ├── bootstrap/       #   early mounts and setup
    │   ├── modes/           #   live / local / disk / shell mode handlers
    │   ├── finalize/        #   post-config cleanup, state dirs, ttys, services
    │   └── testmode/        #   JSON-reporting mode for QEMU integration tests
    ├── cc/                  # Cloud-config applier chains and applier funcs
    ├── cli/                 # app, config, install, rc, upgrade subcommands
    ├── cliinstall/          # Interactive install wizard (ask, install)
    ├── cmdline/             # Kernel cmdline parsing
    ├── command/             # Shell command execution wrapper
    ├── config/              # Config model, readers (files, cmdline, flags, cloud-config), decode, merge, write
    ├── devpopulate/         # Pure-Go /dev node and by-label symlink population
    ├── diskutil/            # Partition table detection and GPT/MBR grow
    ├── enterchroot/         # Squashfs mount, pivot_root and chroot entry
    ├── flagsource/          # Merge cmdline args + flags file + env into one args slice (u-root pattern)
    ├── hostname/            # Hostname management
    ├── iface/               # OS abstraction interfaces
    │   └── osimpl/          #   production implementations
    ├── kernel/              # Kernel version query
    ├── loopdev/             # Loop device attach/detach
    ├── modalias/            # Module alias resolution
    ├── mode/                # Boot mode detection (live/local)
    ├── mount/               # Mount, ForceMount, Mounted, Unmount, mount Pool tracking
    ├── namespace/           # Declarative Dir/Mount/Device/Symlink creation
    ├── questions/           # Interactive prompts
    ├── shadow/              # Pure-Go /etc/shadow password setting
    ├── ssh/                 # Authorized key management
    ├── system/              # Path helpers and component version management
    ├── transferroot/        # Root relocation out of ramfs
    ├── util/                # Decoding and prompt helpers
    ├── version/             # Version variable (set via ldflags)
    ├── virt/                # Virtualization detection (DMI)
    └── writefile/           # File writing with permissions/encoding
```

---

## Build System

Use the Makefile:

| Target | Purpose |
|--------|---------|
| `make build` | `CGO_ENABLED=0 go build -o k3os .` |
| `make test` | `go test -race -covermode=atomic -failfast ./...` |
| `make lint` | `golangci-lint run ./...` |
| `make e2e` | Build and run `e2e/Dockerfile.e2e` |
| `make qemu-integration` | Boot kernel + initramfs in QEMU (live mode) |
| `make qemu-integration-disk` / `-disk-mbr` | QEMU boot from GPT / MBR disk image |
| `make all` | build, test, lint, e2e |

See `integration/qemu/README.md` for QEMU prerequisites.

### GoReleaser

- Static binaries for `linux/amd64` and `linux/arm64` (`CGO_ENABLED=0`, `-tags static_build`)
- Version injected via `-X github.com/petercb/k3os-bin/internal/version.Version`
- `.tar.gz` archives; draft releases with semantic versioning
- Open work: add `linux/riscv64` (`openspec/changes/add-riscv64-build`)

### CI (CircleCI)

- Unit tests (`-race`), build and smoke run on all branches
- E2E (Docker) and QEMU integration jobs (live, GPT disk, MBR disk)
- Release on `master` via `go-semantic-release --hooks goreleaser`

---

## Coding Conventions

- **Formatting**: `gofumpt` + `goimports` (enforced by golangci-lint)
- **Errors**: wrap with `fmt.Errorf("context: %w", err)`; aggregate with `errors.Join`
- **Naming**: standard Go conventions; short lowercase package names
- **Function length**: target under 30 lines; `gocognit` enforces complexity
- **Logging**: `log/slog`; debug level enabled via `--debug` / `K3OS_DEBUG`; fatal errors logged then `os.Exit(1)`
- **Platform code**: Linux-only files use `//go:build linux` with `unsupported.go` stubs so the tree compiles on macOS

### Linting

Linters enabled in `.golangci.yaml`: `bodyclose`, `gocognit`, `gocritic`, `govet` (with shadow), `misspell`, `revive`, `testifylint`, `unconvert`, `unparam`, `unused`. Formatters: `gofumpt`, `goimports`.

---

## Workflow & Validation

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat`, `fix`, `test`, `docs`, `chore`, `refactor`, ...). Branching is `master` plus short-lived feature branches.

After changes, run the relevant checks:

| Changed | Command |
|---------|---------|
| Go code | `make test` and `make lint` |
| Markdown | `markdownlint-cli2 "**/*.md" "#node_modules"` |
| YAML | `yamlfmt .` and `yamllint .` |
| `.circleci/config.yml` | `circleci config validate` |

Pre-commit hooks (`.pre-commit-config.yaml`) cover file hygiene, yamlfmt/yamllint, `go mod tidy`, markdownlint and CircleCI validation.

---

## Key Design Patterns

### Multi-Personality Binary (Reexec)

`main.go` registers `reexec` handlers keyed on `argv[0]`:

- `/init` — live boot (kernel starts the binary as init)
- `/sbin/init` — local boot
- `enter-root` — chroot entry (re-executed by `enterchroot`)
- anything else — the `k3os` CLI app; if `argv[0]` matches a subcommand name, it is run as that subcommand

The init path pivots into the chroot, then re-enters `initrd()` post-chroot (detected via the `/.base` sentinel) to run the Go init sequence in `internal/boot` (see `openspec/specs/boot-init-sequence/spec.md`).

### Declarative Namespace Creation

`internal/namespace` defines `Creator` elements (`Dir`, `Mount`, device nodes, symlinks) that are applied in order, optionally recording mounts in a `mount.Pool` so they can be unmounted in reverse order. Boot code describes the desired filesystem layout as data rather than imperative syscalls.

### Applier Chain

`cc.Applier` holds injected dependencies (`iface.*`, `shadow.PasswordSetter`) and composes phase-specific chains of `func(*config.CloudConfig) error`; all errors are collected with `errors.Join`:

- `InitApply`: modules, sysctls, hostname, write-files, environment, initcmd
- `BootApply`: data sources, init appliers, DNS, WiFi, passwords, SSH, k3s, bootcmd
- `InstallApply`: k3s with restart
- `RunApply`: full set including runcmd

### Config Merging

Sources are merged in priority order:

1. System config (`/k3os/system/config.yaml`)
2. Local config (`/var/lib/rancher/k3os/config.yaml`)
3. Config directory (`/var/lib/rancher/k3os/config.d/*.yaml`)
4. Cloud-config data sources
5. Kernel command line (`k3os.*`)

`mapstructure/v2` decodes into structs with custom hooks (string to bool, string to slice, key normalization); `mergo` performs deep map merges with override semantics.

### Component Version Management

Upgrades use a symlink scheme under `/k3os/system/<component>/`: `current` and `previous` point at versioned directories. `CopyComponent` swaps `current` and preserves `previous` for rollback.

### Disk Handling

`internal/diskutil` detects the partition table type and grows partitions for GPT (go-blockdevice) and MBR (`rekby/mbr`) via `iface.PartitionGrower`. Block device probing goes through `iface.BlockProber`, backed by go-blockdevice `blkid`.

### Cgroups

`k3os rc` mounts the cgroup v2 unified hierarchy.

---

## Security Considerations

- Most operations require root
- SSH keys written with `0600`, `.ssh` with `0700`
- Passwords hashed in pure Go (`internal/shadow`), no `chpasswd` shell-out
- Static, CGO-free binary eliminates native library attack surface
- Config may contain secrets (WiFi passphrases, tokens); do not log them

---

## Performance Considerations

- Static binary for fast load
- Boot path is critical: minimize I/O and syscalls in `transferroot`, `enterchroot` and `internal/boot`
- Module loading checks `/proc/modules` before invoking modprobe
- Config is merged once at boot
