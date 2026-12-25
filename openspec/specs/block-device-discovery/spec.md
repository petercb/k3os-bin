# block-device-discovery Specification

## Purpose

Defines how k3OS finds block devices by label and filesystem type and populates `/dev` nodes and `/dev/disk/by-*` symlinks without udev, in pure Go. Implemented in `internal/iface/osimpl/block.go` and `internal/devpopulate`; replaces the former `blkid` shell-outs.

## Requirements

### Requirement: Label lookup

`SysfsBlockProber.FindByLabel` SHALL resolve `/dev/disk/by-label/<label>` and return the cleaned absolute device path (resolving relative link targets against the by-label directory). It SHALL reject labels containing `/` or `..` and return an error if the link does not exist.

#### Scenario: Relative symlink

- **WHEN** `/dev/disk/by-label/K3OS_STATE` points to `../../sda2`
- **THEN** the result is `/dev/sda2`

#### Scenario: Path traversal

- **WHEN** the label contains `..` or `/`
- **THEN** an "invalid label" error is returned

### Requirement: Disk listing

`ListDisks` SHALL list `/sys/block` entry names excluding names that start with `loop`, `ram`, `dm-`, `zram`, `nbd`, `sr` or `md`.

#### Scenario: Filtering

- **WHEN** `/sys/block` contains `sda`, `loop0` and `sr0`
- **THEN** only `sda` is returned

### Requirement: Filesystem probing

`ProbeFS` SHALL return the filesystem name reported by `go-blockdevice` blkid probing (without locking) and an empty string on error.

#### Scenario: Probe failure

- **WHEN** the device cannot be probed
- **THEN** the empty string is returned

### Requirement: Mount device specifiers

`mount.Mount`/`ForceMount` SHALL translate `LABEL=<x>` and `UUID=<x>` device strings through the by-label and by-uuid symlinks, leaving the string unchanged when the link cannot be resolved.

#### Scenario: Label specifier

- **WHEN** the device is `LABEL=K3OS_STATE`
- **THEN** the by-label symlink target is mounted

### Requirement: Device population

`devpopulate.PopulateDev` SHALL enumerate `/sys/class/block` (disks and their partition children, where a child name is the parent name followed by digits or `p`+digits), create missing block device nodes (mode 0660) from each device's sysfs `dev` file, probe each existing node for label and UUID (using the partition table's first labelled partition entry as a fallback when the device has no filesystem label or UUID), and create `/dev/disk/by-label/<label>` and `/dev/disk/by-uuid/<uuid>` symlinks targeting `../../<name>`. Probe failures and symlink failures SHALL be logged at debug level and SHALL NOT abort population.

#### Scenario: Labelled partition

- **WHEN** `/dev/sda2` has filesystem label `K3OS_STATE`
- **THEN** `/dev/disk/by-label/K3OS_STATE` is a symlink to `../../sda2`

#### Scenario: Missing node

- **WHEN** `/dev/sda1` does not exist but `/sys/class/block/sda1/dev` contains `8:1`
- **THEN** a block node with major 8 and minor 1 is created

#### Scenario: Unprobeable device

- **WHEN** probing a device fails
- **THEN** it is skipped and the remaining devices are processed

### Requirement: Population during rc

Device population SHALL run as part of the rc hotplug step after module loading (see early-boot-runtime).

#### Scenario: Boot

- **WHEN** `rc.Run` executes
- **THEN** `devpopulate.PopulateDev(DefaultOptions())` is invoked and errors are only logged
