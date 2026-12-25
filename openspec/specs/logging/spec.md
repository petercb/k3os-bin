# logging Specification

## Purpose

Defines structured logging conventions across the binary: the standard library `log/slog` is the logging API and `logrus` is not used. Implemented in `main.go`, `internal/boot`, `internal/cli/app`, `internal/enterchroot` and throughout `internal/`.

## Requirements

### Requirement: slog everywhere

Production code in `main.go` and `internal/` SHALL log through `log/slog` with a message and key/value attributes (e.g. `slog.Error("failed to mount", "error", err)`), and the module SHALL NOT depend on `sirupsen/logrus`. The early rc step helpers MAY use the standard `log` package for simple diagnostics.

#### Scenario: Dependency check

- **WHEN** `go.mod` is inspected
- **THEN** it does not list `logrus`

### Requirement: Text handler to stderr

Init and CLI code that configures logging SHALL install a `slog.TextHandler` writing to stderr.

#### Scenario: Init start

- **WHEN** the init orchestrator starts
- **THEN** the default logger is a text handler at Info level

### Requirement: Kernel command line debug switch

The init orchestrator SHALL lower its shared `slog.LevelVar` to Debug after bootstrap when the kernel command line contains `k3os.debug`. Before `/proc` is mounted the bootstrap phase SHALL log at Info level only, because the flag cannot yet be read. The pre-chroot init path SHALL set `enterchroot.DebugCmdline` to `k3os.debug` so that `enterchroot.Mount` switches to a Debug text handler and exports `ENTER_DEBUG=true` to the enter-root process.

#### Scenario: Debug cmdline

- **WHEN** `k3os.debug` is present
- **THEN** debug-level records appear after bootstrap and enter-root is started with `ENTER_DEBUG=true`

#### Scenario: Enter-root debug

- **WHEN** `ENTER_DEBUG=true` in the enter-root process
- **THEN** a debug-level text handler is installed

### Requirement: CLI debug flag

The root CLI SHALL accept `--debug` (env `K3OS_DEBUG`) and, when set, install a Debug-level text handler on stderr before running subcommands.

#### Scenario: Env debug

- **WHEN** `K3OS_DEBUG=true k3os config --dump` runs
- **THEN** debug records are emitted to stderr

### Requirement: Fatal errors

An error returned from CLI execution SHALL be logged with `slog.Error("fatal error", "error", err)` and cause exit status 1.

#### Scenario: Bad command

- **WHEN** an unknown subcommand is given
- **THEN** the process exits 1
