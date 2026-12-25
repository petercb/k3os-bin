# k3os binary

![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/petercb/k3os-bin)
![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/petercb/k3os-bin?label=release&sort=semver)
[![CircleCI](https://dl.circleci.com/status-badge/img/gh/petercb/k3os-bin/tree/master.svg?style=svg)](https://dl.circleci.com/status-badge/redirect/gh/petercb/k3os-bin/tree/master)

This is the k3os binary cli used in [k3OS](https://github.com/petercb/k3os)

## Init Subsystem

The init subsystem (`internal/boot/`) handles the entire early-userspace boot
sequence, from mounting filesystems and detecting the boot mode through to
handing off control to `/sbin/init`. This replaces the legacy shell scripts
with a testable, type-safe Go implementation.

See [openspec/specs/boot-init-sequence/spec.md](openspec/specs/boot-init-sequence/spec.md)
for the full specification.

## Development

The Makefile wraps the common tasks (Linux is required to run the full test
suite; use Docker on macOS, see [docs/unit_testing_guideline.md](docs/unit_testing_guideline.md)):

```bash
make build   # static k3os binary
make test    # unit tests with race detector
make lint    # golangci-lint
make e2e     # Docker end-to-end tests
make qemu-integration  # QEMU boot test (see integration/qemu/README.md)
```

Further reading:

- [docs/PRD.md](docs/PRD.md) - scope and goals
- [docs/technical.md](docs/technical.md) - conventions and package layout
- [docs/architecture.mermaid](docs/architecture.mermaid) - architecture diagram
- `openspec/specs/` - current behavioural specs; `openspec/changes/` - in-flight work
- [AGENTS.md](AGENTS.md) - guidance for AI coding agents
