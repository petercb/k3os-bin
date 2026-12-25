# multi-personality-binary Specification

## Purpose

Defines how the single static `k3os` binary selects its role (init, enter-root, or CLI) from `argv[0]`, and the pre-chroot relocation path. Implemented in `main.go`, `internal/transferroot`, `internal/enterchroot` and `internal/cli`.

## Requirements

### Requirement: Reexec registration

`main` SHALL register `/init` and `/sbin/init` with `github.com/moby/sys/reexec` as the init personality and `enter-root` as the enterchroot personality, and SHALL run the CLI only when `reexec.Init()` reports that no registered personality matched.

#### Scenario: Invoked as init

- **WHEN** `argv[0]` is `/init` or `/sbin/init`
- **THEN** the init personality runs instead of the CLI

#### Scenario: Invoked as enter-root

- **WHEN** `argv[0]` is `enter-root`
- **THEN** `enterchroot.Enter` runs

### Requirement: Subcommand dispatch by binary name

When running as the CLI and the base name of `argv[0]` is not `k3os` but equals the name or an alias of a subcommand, the binary SHALL behave as if that subcommand had been given first. Unrecoverable errors SHALL be logged via slog and exit with status 1.

#### Scenario: Symlink name

- **WHEN** the binary is invoked through a symlink named `config`
- **THEN** the `config` subcommand runs with the remaining arguments

### Requirement: CLI command set

The CLI (urfave/cli v3, name `k3os`) SHALL expose the subcommands `rc` (deprecated, root only), `config` (alias `cfg`, root only), `install` (root only, hidden when the recorded mode is `local`) and `upgrade`, plus a global `--debug` flag (env `K3OS_DEBUG`).

#### Scenario: config flags

- **WHEN** `k3os config` is run as root
- **THEN** `--install` applies the install phase, `--dump` prints the merged configuration as YAML, `--dump-json` prints it as JSON, no flag applies the full run phase, and `--initrd`/`--boot` remain as deprecated flags running the init/boot phases

#### Scenario: Non-root

- **WHEN** `rc`, `config` or `install` is run by a non-root user
- **THEN** it fails with "must be run as root"

### Requirement: Upgrade command

`k3os upgrade` SHALL require components to be selected (`--kernel`, `--rootfs`, or hidden `--k3os`/`--k3s`; `--rootfs` implies k3os and k3s), reject identical source and destination, take an exclusive non-blocking flock on a lock file (default `/run/k3os/upgrade.lock`), and copy each selected component with `system.CopyComponent`.

#### Scenario: Component copy

- **WHEN** a component's source version differs from the destination's `current`
- **THEN** the version directory is copied into the destination, the old `current` is preserved as `previous`, and `current` is atomically re-pointed at the new version

#### Scenario: Same version

- **WHEN** the destination's current version equals the source's
- **THEN** the component is skipped

#### Scenario: Post-upgrade actions

- **WHEN** at least one component was copied
- **THEN** `--sync` syncs filesystems and `--reboot` reboots via `nsenter ... reboot` on PID 1's namespaces

### Requirement: Pre-chroot relocation

The init personality SHALL, when `/.base` does not exist (pre-chroot), set the debug cmdline key to `k3os.debug`, call `transferroot.Relocate`, remount `/` read-write, and call `enterchroot.Mount("./k3os/data", ...)`. `Relocate` SHALL do nothing if `K3OS_RELOCATED=true` (and clear it); if the current directory is on ramfs or tmpfs it SHALL copy the root filesystem to a new tmpfs at `/mnt`, move-mount and chroot into it, and re-exec `/init` with `K3OS_RELOCATED=true`.

#### Scenario: Rootfs in ramfs

- **WHEN** the initramfs root is ramfs/tmpfs
- **THEN** the tree is copied into a fresh tmpfs, the old contents removed, and `/init` re-executed

#### Scenario: Remount failure

- **WHEN** the rw remount fails
- **THEN** an error is logged but boot continues

### Requirement: Enter-root pivot

`enterchroot.Mount` SHALL ensure loop device nodes exist, locate the root image (env `ENTER_ROOT`, `<argv0>.root`, `<argv0>.squashfs`, or an image appended to the binary), loop-attach it read-only when it is a file, and re-exec itself as `enter-root` (directly when PID 1, otherwise in new PID/UTS/IPC/mount namespaces). `Enter` SHALL raise RLIMIT_NOFILE, NPROC and MEMLOCK, mount (or bind) the image on `<data>/usr`, symlink missing top-level paths into `usr/`, `pivot_root` into the data dir with old root at `.base`, make it rprivate, chroot, and exec the binary as `/init` so the post-chroot init personality runs.

#### Scenario: Post-chroot detection

- **WHEN** `/init` is executed and `/.base` exists
- **THEN** the Go init orchestrator (boot-init-sequence) runs instead of relocation and enter-root

#### Scenario: Missing squashfs support

- **WHEN** mounting the squashfs fails and `/proc/filesystems` lacks squashfs
- **THEN** the error includes a message that the kernel lacks squashfs support

### Requirement: Test mode hook

When `k3os.test_mode` is on the kernel command line the init personality SHALL replace the final exec of `/sbin/init` and the rescue function with the test verifier (see qemu-integration-testing).

#### Scenario: Test mode

- **WHEN** `k3os.test_mode` is present
- **THEN** verification runs and the machine powers off instead of exec'ing `/sbin/init`
