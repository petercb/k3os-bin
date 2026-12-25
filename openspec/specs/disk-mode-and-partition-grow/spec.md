# disk-mode-and-partition-grow Specification

## Purpose

Defines growth of the `K3OS_STATE` partition and its filesystem when a `growpart` marker is present, supporting both GPT and MBR partition tables in pure Go. Implemented in `internal/diskutil` and used by the disk mode handler and the finalizer.

## Requirements

### Requirement: Partition table detection

`diskutil.ProbePartitionTableType` SHALL read the first 520 bytes of the device and return `gpt` when the MBR signature 0x55AA is present, the first partition type is 0xEE and bytes 512-519 equal `EFI PART`; `dos` when the MBR signature is present otherwise; and `unknown` for unreadable, too-small or unsigned devices.

#### Scenario: Protective MBR with GPT header

- **WHEN** the first partition type is 0xEE and a GPT header follows
- **THEN** the type is `gpt`

#### Scenario: Unsigned device

- **WHEN** bytes 510-511 are not 0x55 0xAA
- **THEN** the type is `unknown`

### Requirement: Unified partition grower

`diskutil.PartitionGrower.GrowPartition(device, partNum)` SHALL reject `partNum < 1`, detect the table type and dispatch to the GPT or MBR implementation, and return an "unsupported partition table type" error for any other type. It SHALL implement `iface.PartitionGrower`.

#### Scenario: Unknown table

- **WHEN** the device has no recognised partition table
- **THEN** an error mentioning the unsupported type is returned

### Requirement: GPT growth

GPT growth SHALL use `siderolabs/go-blockdevice/v2` to compute the available growth for the partition, do nothing when it is zero, otherwise grow the partition to the end of usable space, write the table and request a kernel partition resize, logging (not failing) if the kernel resize fails.

#### Scenario: Free space after partition

- **WHEN** free space follows the partition
- **THEN** the partition's last LBA is extended and the table is rewritten

#### Scenario: Already maximal

- **WHEN** there is no available growth
- **THEN** nothing is written

### Requirement: MBR growth

MBR growth SHALL use `github.com/rekby/mbr`, accept primary partition numbers 1-4 only, fail for empty partitions, compute the maximum length from the device size (regular-file size or BLKGETSIZE64, 512-byte sectors) capped to 32 bits, do nothing if the partition is already at least that long, and otherwise rewrite the MBR, sync, and issue `BLKRRPART` when the target is not a regular file.

#### Scenario: Invalid number

- **WHEN** the partition number is 0 or 5
- **THEN** an "invalid MBR partition number" error is returned

#### Scenario: Grow image file

- **WHEN** a partition on a 100 MiB image is smaller than the space after its start
- **THEN** its LBA length becomes total sectors minus start sector

#### Scenario: Block device

- **WHEN** the target is a block device
- **THEN** BLKRRPART is issued after writing

### Requirement: Disk-mode grow flow

In disk mode, when `<target>/k3os/system/growpart` contains `<device> <partnum>` the handler SHALL (falling back to the `K3OS_STATE` label lookup if `<device><partnum>` does not exist) unmount the state mount, grow the partition, run `e2fsck -fy` then `resize2fs` on the partition, remount, and remove the marker. If the partition grow fails it SHALL skip `e2fsck` and `resize2fs`, log a warning, and still remount. Failures of `e2fsck` or `resize2fs` SHALL be logged without aborting.

#### Scenario: Grow failure

- **WHEN** `GrowPartition` returns an error
- **THEN** filesystem tools are not run and the state partition is still remounted

#### Scenario: Marker removal

- **WHEN** the grow flow completes
- **THEN** the `growpart` marker is removed (failure to remove is only a warning)

### Requirement: Local-mode grow flow

In the finalizer the same grow SHALL be performed against `/k3os/system/growpart` in `local` mode only, running `resize2fs` (without `e2fsck`) after a 2 second pause, and failures SHALL be returned as errors.

#### Scenario: Resize failure

- **WHEN** `resize2fs` fails in local mode
- **THEN** finalization fails with the error
