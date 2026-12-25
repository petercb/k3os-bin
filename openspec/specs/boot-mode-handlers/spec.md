# boot-mode-handlers Specification

## Purpose

Defines the per-mode setup performed by the `modes` registry (`internal/boot/modes`) between mode detection and finalization.

## Requirements

### Requirement: Mode registry

The registry SHALL provide handlers for exactly `disk`, `local`, `live`, `install` and `shell` and return an "unknown mode" error for any other name.

#### Scenario: Unknown mode

- **WHEN** a handler is requested for `bogus`
- **THEN** an error `unknown mode: "bogus"` is returned

### Requirement: Live and install setup

The `live` and `install` handlers SHALL run the shared live setup: SetupBase, SetupKernel, SetupPasswd, SetupMotd.

#### Scenario: Base from ISO label

- **WHEN** a device labelled `K3OS` exists
- **THEN** it is mounted read-only on `/.base`

#### Scenario: Base from USB disks

- **WHEN** no `K3OS` labelled device exists
- **THEN** the block prober's disk list (excluding loop, ram, dm-, zram, nbd, sr and md devices) is tried for mounting on `/.base`, retrying up to 5 times with a 1 second sleep, after which an error is returned

#### Scenario: Kernel squashfs in live mode

- **WHEN** the kernel squashfs exists under the system root
- **THEN** it is mounted on `/run/k3os/kernel`, its modules and firmware are bind-mounted onto `/lib/modules` and `/lib/firmware`, and the squashfs is then unmounted

#### Scenario: Password and motd

- **WHEN** live setup runs
- **THEN** `passwd -d rancher` removes the rancher password and install instructions are appended to `/etc/motd`

### Requirement: Shell mode

The `shell` handler SHALL run the live setup and then exec `/bin/bash`.

#### Scenario: Shell mode

- **WHEN** live setup succeeds
- **THEN** bash replaces the process

### Requirement: Local mode

The `local` handler SHALL persist SSH host keys and the rancher node directory: if `/var/lib/rancher/k3os/ssh` does not exist `/etc/ssh` SHALL be copied there; `/etc/ssh` SHALL then be replaced by a symlink to it. It SHALL create `/var/lib/rancher/k3os/node` and symlink `/etc/rancher/node` to it.

#### Scenario: First local boot

- **WHEN** the persistent ssh directory is absent
- **THEN** `/etc/ssh` is copied to it before being replaced with a symlink

### Requirement: Disk mode sequence

The `disk` handler SHALL run in order: SetupMounts, SetupK3OS, SetupKernelSquashfs, SetupInit, SetupK3s, Takeover, CleanupEphemeral, PivotAndExec.

#### Scenario: State mount

- **WHEN** SetupMounts runs
- **THEN** the `K3OS_STATE` device is resolved by label (up to 10 attempts, 1 second apart), its filesystem type is probed, and it is mounted on `/run/k3os/target`

#### Scenario: Installing k3os binary

- **WHEN** `<target>/k3os/system/k3os/current/k3os` is absent and `/.base/k3os/system/k3os/current/k3os` exists
- **THEN** the binary is copied to `<target>/k3os/system/k3os/<VERSION_ID>/k3os` via a temp file and rename, and `current` is symlinked to `<VERSION_ID>`

#### Scenario: Kernel squashfs copy

- **WHEN** the squashfs exists in `/.base` but not in the target
- **THEN** it is copied into the target kernel directory

#### Scenario: Init symlink

- **WHEN** `<target>/sbin/init` does not exist (checked with lstat)
- **THEN** it is created as a symlink to `../k3os/system/k3os/current/k3os`

#### Scenario: k3s current link

- **WHEN** `k3s/current/k3s` is absent and a real (non-symlink) version directory exists
- **THEN** `current` is symlinked to that directory

#### Scenario: Takeover

- **WHEN** `k3os/system/takeover` exists
- **THEN** a `factory-reset` marker is written, everything in the target except `boot`, `k3os` and `sbin` is removed, `sbin` is pruned to `init`, `k3s`, `k3os`, `boot` is pruned to entries starting with `g`, `k3os/data` and the takeover marker are removed, and the machine is rebooted with `reboot -f` (or `poweroff -f` if `k3os/system/poweroff` exists)

#### Scenario: Ephemeral cleanup

- **WHEN** a `factory-reset` or `ephemeral` marker exists
- **THEN** `k3os/data` and the `factory-reset` marker are removed

#### Scenario: Pivot

- **WHEN** PivotAndExec runs
- **THEN** `/dev/loop0` is detached (best effort), `/` is made rprivate, `<target>/.root` is created, `pivot_root` into the target is done, and `/sbin/init` is exec'd with `K3OS_MODE=local` added to the environment
