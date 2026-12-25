# boot-init-sequence Specification

## Purpose

Defines the Go init orchestrator that runs inside the k3OS root after `enter-root` has pivoted into it: bootstrap, boot-mode detection, mode handler execution, finalization, and the rescue fallback. Implemented in `internal/boot`, `internal/boot/bootstrap`, `internal/mode` and `internal/boot/finalize`.

## Requirements

### Requirement: Init phase ordering

The orchestrator (`boot.Init.Run`) SHALL execute, in order: bootstrap, debug-log enablement, console redirect, mode detection, propagation of the detected mode to the finalizer, mode handler lookup and execution, boot finalization, and finally exec of `/sbin/init`. A failure in bootstrap, mode detection, handler lookup, handler execution, finalization or the final exec SHALL invoke the rescue function and stop the sequence.

#### Scenario: Successful boot

- **WHEN** every phase succeeds
- **THEN** the process is replaced by `/sbin/init` and the orchestrator does not return

#### Scenario: Phase failure

- **WHEN** any phase returns an error
- **THEN** the error is logged, the rescue function is invoked (exec of `/bin/bash` in production) and later phases are skipped

### Requirement: Console redirect

After bootstrap the orchestrator SHALL redirect stdin, stdout and stderr to `/dev/console`. A redirect failure SHALL be logged as a warning and SHALL NOT abort boot.

#### Scenario: Console missing

- **WHEN** `/dev/console` cannot be opened
- **THEN** a warning is logged and boot continues

### Requirement: Bootstrap steps

The bootstrapper SHALL run these steps in order and stop on the first error: SetupEtc, SetupModules, SetupUsers, SetupRC, SetupDirs, SetupKernel, SetupConfig.

#### Scenario: /etc setup

- **WHEN** SetupEtc runs
- **THEN** `/etc` and `/proc` are created, tmpfs is force-mounted on `/etc`, proc on `/proc`, and `/usr/etc` is copied into `/etc`

#### Scenario: Module bind mounts

- **WHEN** `.base/lib/modules/<kernel version>` or `.base/lib/firmware` exists
- **THEN** it is bind-mounted onto `/lib/modules` or `/lib/firmware` respectively

#### Scenario: Default user creation

- **WHEN** SetupUsers runs
- **THEN** pure-Go file edits replace `/bin/ash` with `/bin/bash` in `/etc/passwd`, add group `sudo` (GID 101, member `rancher`), group `rancher` (GID 1000), user `rancher` (UID 1000, home `/home/rancher`, shell `/bin/bash`) with a locked shadow entry, and create `/home/rancher`

#### Scenario: Run control

- **WHEN** SetupRC runs
- **THEN** the in-process `rc.Run` function is invoked (see early-boot-runtime) and `/run/k3os` is then created by SetupDirs

### Requirement: Kernel squashfs setup in bootstrap

SetupKernel SHALL search for `kernel.squashfs` under `system.RootPath("kernel", <version>)` and under the same path prefixed with `/.base`; if neither exists it SHALL succeed without action. If found it SHALL attach the file to a read-only loop device (setting autoclear), mount it as squashfs on `/run/k3os/kernel`, and bind-mount its `lib/modules` and `lib/firmware` onto `/usr/lib/modules` and `/usr/lib/firmware`. The squashfs mount SHALL be left mounted.

#### Scenario: Squashfs found after pivot

- **WHEN** the squashfs exists only at `/.base/k3os/system/kernel/<version>/kernel.squashfs`
- **THEN** it is loop-attached from that path and mounted

#### Scenario: No squashfs

- **WHEN** no squashfs exists at either location
- **THEN** SetupKernel returns nil

### Requirement: Initrd config application in bootstrap

SetupConfig SHALL run the initrd-phase cloud-config application (`cliconfig.RunInitrd`, i.e. `InitApply`) unless the bootstrapper's `Mode` is `local`.

#### Scenario: Local mode skip

- **WHEN** the bootstrapper's Mode is `local`
- **THEN** the config runner is not called

### Requirement: Boot mode detection

`mode.Detector.Detect` SHALL determine the mode as follows. The `rescue` flag on the kernel command line SHALL force `shell`; otherwise `k3os.mode` is used. A mode given on the command line SHALL be used immediately. Otherwise detection SHALL loop, once per second, until a 30 second timeout, applying per pass: (1) a block device labelled `K3OS_STATE` yields `disk`; (2) a non-empty `K3OS_MODE` environment variable overrides; (3) if still unset, `k3os.fallback_mode`; (4) if still unset and the filesystem type of `/` is not tmpfs, `local`. The result SHALL be validated against `disk`, `local`, `live`, `install`, `shell` and written to `<state dir>/mode` (default `/run/k3os/mode`).

#### Scenario: Rescue wins

- **WHEN** the command line contains `rescue` and `k3os.mode=disk`
- **THEN** the mode is `shell`

#### Scenario: State partition present

- **WHEN** a `K3OS_STATE` labelled device exists and no override is set
- **THEN** the mode is `disk`

#### Scenario: Environment override

- **WHEN** `K3OS_MODE=install` is set and `K3OS_STATE` exists
- **THEN** the mode is `install`

#### Scenario: Non-tmpfs root

- **WHEN** nothing else matches and `/` is not tmpfs
- **THEN** the mode is `local`

#### Scenario: Undeterminable mode

- **WHEN** no probe yields a mode before the timeout
- **THEN** an error "failed to determine boot mode" is returned

#### Scenario: Invalid mode

- **WHEN** the resolved mode is not one of the five valid modes
- **THEN** an "invalid mode" error is returned and no mode file is written

### Requirement: Mode lookup helper

`mode.Get` SHALL read the trimmed contents of the mode state file and return an empty string, without error, if the file does not exist.

#### Scenario: Missing mode file

- **WHEN** the file is absent
- **THEN** `Get` returns "" and a nil error

### Requirement: Boot finalization steps

The finalizer SHALL run, in order, stopping on first error: SetupMounts, GrowLive, SetupHostname, SetupHosts, SetupRoot, SetupTTYs, SetupSudoers, SetupServices, SetupConfig, SetupManifests, SetupStateDirs, Cleanup.

#### Scenario: Base mounts

- **WHEN** SetupMounts runs
- **THEN** `/.base/boot` is bind-mounted on `/boot` and `/.base/k3os/system` is read-only bind-mounted on `/k3os/system` when they exist, and `/.base` is lazily unmounted repeatedly until no longer mounted

#### Scenario: Hostname

- **WHEN** `/etc/hostname` does not exist
- **THEN** it is written from the persisted `/var/lib/rancher/k3os/hostname` if present, otherwise a `k3os-<random uint32>` name is generated, persisted there and written to `/etc/hostname`

#### Scenario: Hosts file

- **WHEN** `/etc/hosts` does not exist
- **THEN** it is generated with localhost entries and a `127.0.1.1` entry for the hostname

#### Scenario: TTYs

- **WHEN** SetupTTYs runs
- **THEN** getty inittab and securetty entries are appended for each existing `/dev/tty1`..`tty6` and for each `console=` device (default baud 9600) from the kernel command line whose device node exists

#### Scenario: Sudoers

- **WHEN** SetupSudoers runs
- **THEN** `/etc/sudoers.d/sudo` is written with mode 0440 granting `%sudo` full access and `rancher` NOPASSWD access

#### Scenario: OpenRC services

- **WHEN** SetupServices runs
- **THEN** OpenRC services are symlinked into the sysinit, boot, default and shutdown runlevels, and hypervisor guest services are added per the virtualization detector (kvm/qemu: qemu-guest-agent; microsoft/hyperv: hv_kvp/fcopy/vss daemons; vmw/vmware: open-vm-tools), with a detector error treated as "no hypervisor"

#### Scenario: Boot config and manifests

- **WHEN** SetupConfig and SetupManifests run
- **THEN** boot-phase cloud-config application (`cliconfig.RunBoot`, i.e. `BootApply`) is invoked, and `/usr/share/rancher/k3s/server/manifests` is copied to `/var/lib/rancher/k3s/server/manifests` skipping `*.example` files

#### Scenario: Cleanup

- **WHEN** Cleanup runs
- **THEN** everything in `/run/k3os` except `kernel` is removed and the detected mode is written to `/run/k3os/mode`

### Requirement: Live partition growth in finalization

GrowLive SHALL act only when the mode is `local` and `/k3os/system/growpart` exists. It SHALL grow the partition through the `PartitionGrower`, wait 2 seconds, run `resize2fs` on the partition and remove the marker; if the named partition device does not exist it SHALL locate the partition by the `K3OS_STATE` label.

#### Scenario: Not local

- **WHEN** the mode is not `local`
- **THEN** GrowLive does nothing

### Requirement: Rescue shell

The rescue function SHALL log guidance to run with `k3os.debug` and then exec `/bin/bash`.

#### Scenario: Rescue

- **WHEN** a phase fails
- **THEN** the log states "dropping to shell" and bash replaces the process

### Requirement: Debug logging via kernel command line

The orchestrator SHALL install an slog text handler at Info level at start and lower the level to Debug once bootstrap has mounted `/proc` if the kernel command line contains `k3os.debug`.

#### Scenario: Debug flag

- **WHEN** `k3os.debug` is on the command line
- **THEN** debug records are emitted after bootstrap
