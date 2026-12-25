# early-boot-runtime Specification

## Purpose

Defines the early run-control (`rc`) phase and its supporting packages: the declarative filesystem namespace, mount tracking pool, mount helper, module alias loading, clock, loopback network and hostname set-up. Implemented in `internal/cli/rc`, `internal/namespace`, `internal/mount`, `internal/modalias`.

## Requirements

### Requirement: rc sequence

`rc.Run` SHALL execute, in order: mounts, hotplug, clock, loopback, hostname, resolv.conf. Individual step failures SHALL be logged and SHALL NOT abort the sequence; `Run` returns nil.

#### Scenario: Step failure

- **WHEN** setting the RTC fails
- **THEN** the error is logged and the loopback step still runs

### Requirement: Declarative namespace pattern

The early filesystem layout SHALL be declared as an ordered `[]namespace.Creator` made of `Dir`, `Mount`, `Dev`, `Symlink` and `Write` creators, each with a `Create()` and `String()` method, and applied with `namespace.Apply` or `namespace.ApplyTracked`. A creator error SHALL be logged as a warning and SHALL NOT stop processing; `ErrSilentSkip` SHALL be skipped without logging. A `Mount` marked `Silent` SHALL turn mount or mkdir failures into `ErrSilentSkip`. `Dev` and `Symlink` creators SHALL treat "already exists" as success.

#### Scenario: Failing creator

- **WHEN** one creator returns an error
- **THEN** the remaining creators are still applied and `Apply` returns nil

#### Scenario: Silent mount

- **WHEN** a Silent mount (e.g. debugfs) fails
- **THEN** no warning is logged

### Requirement: rc namespace contents

The rc namespace SHALL mount `/proc`, tmpfs `/run` and `/tmp`, create the standard `/var` and `/home` directories, link `/var/run` to `/run`, mount devtmpfs on `/dev`, create the console, tty1, tty, null and kmsg device nodes and the `/dev/fd`, `stdin`, `stdout`, `stderr`, `kcore` symlinks, mount mqueue, shm and devpts under `/dev`, mount sysfs on `/sys` plus the optional securityfs, debugfs, configfs, fusectl, selinuxfs, pstore, efivarfs and binfmt_misc filesystems as silent mounts, mount the cgroup v2 unified hierarchy on `/sys/fs/cgroup`, and finally mark `/` recursively shared.

#### Scenario: cgroup v2

- **WHEN** the namespace is applied
- **THEN** `cgroup2` is mounted on `/sys/fs/cgroup` with nodev, noexec, nosuid

### Requirement: Mount pool tracking

`ApplyTracked` SHALL record every successfully created creator that implements `Trackable` (i.e. `Mount`) in a `mount.Pool` in creation order, and SHALL NOT record failed or silently skipped mounts or non-mount creators; a nil pool SHALL behave like `Apply`. `Pool.UnmountAll(flags)` SHALL unmount recorded targets in reverse order, collect errors with `errors.Join` and empty the pool. `rc.MountPool` is the package-level pool used for the rc namespace.

#### Scenario: Reverse unmount

- **WHEN** mounts A then B were recorded
- **THEN** `UnmountAll` unmounts B before A

#### Scenario: Failed mount

- **WHEN** a mount creator fails
- **THEN** it is not in the pool

### Requirement: Mount helper

`mount.Mount` SHALL parse fstab-style option strings into flags and data, skip mounting when the target already appears in `/proc/self/mountinfo` (except for remounts), and `mount.ForceMount` SHALL mount regardless. A read-only bind mount SHALL be followed by a remount to apply the read-only flag.

#### Scenario: Already mounted

- **WHEN** the target is already a mount point
- **THEN** `Mount` returns without mounting

#### Scenario: Read-only bind

- **WHEN** options are `ro,bind`
- **THEN** a bind mount is followed by a remount with the read-only flag

### Requirement: Module loading by modalias

The hotplug step SHALL read every `/sys/bus/*/devices/*/modalias`, resolve each alias with glob matching against `/lib/modules/<kernel>/modules.alias`, and load the module via modprobe; "module isn't in the module directory" errors SHALL be ignored. For `usb*` entries under `/sys/devices` with a `uevent` file it SHALL write `add` to the uevent file. It SHALL then populate `/dev` (see block-device-discovery).

#### Scenario: Missing alias file

- **WHEN** `modules.alias` does not exist
- **THEN** the lookup table is empty and aliases are loaded as-is

### Requirement: Hardware clock

The clock step SHALL read `/dev/rtc` via u-root `rtc` and set the system time (second precision) through `settimeofday`.

#### Scenario: No RTC

- **WHEN** the RTC cannot be opened
- **THEN** the error is logged and boot continues

### Requirement: Loopback network

The loopback step SHALL call u-root `libinit.NetInit()` (netlink based) to bring up loopback networking, replacing the former `ip link` shell-out.

#### Scenario: Network init

- **WHEN** the loopback step runs
- **THEN** `libinit.NetInit` is invoked in-process

### Requirement: Hostname persistence in rc

The hostname step SHALL set the kernel hostname from `/etc/hostname` when non-empty; if the hostname is then empty or `(none)` it SHALL set `k3os-<eth0 MAC without colons>`. The resolv.conf step SHALL, if `/etc/resolv.conf` is a symlink, create its target's directory and empty target file.

#### Scenario: Unset hostname

- **WHEN** `/etc/hostname` is empty, the kernel hostname is `(none)` and eth0 has MAC `aa:bb:cc:dd:ee:ff`
- **THEN** the hostname becomes `k3os-aabbccddeeff`
