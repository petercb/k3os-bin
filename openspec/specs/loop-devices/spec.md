# loop-devices Specification

## Purpose

Defines the in-repo loop device implementation that replaced `go-losetup`. Implemented in `internal/loopdev` (with `osimpl.LoopPathDetacher` and `enterchroot` ensureloop).

## Requirements

### Requirement: Loop attach

`loopdev.Attacher.Attach(backingFile, offset, readOnly)` SHALL open the backing file (read-only when `readOnly`), find a free loop device through u-root's loop device discovery, verify the returned path starts with `/dev/loop`, open it read-write, associate the file with `LOOP_SET_FD`, and set the offset and read-only flag with `LOOP_SET_STATUS64`. It SHALL return an `iface.LoopDevice`.

#### Scenario: Read-only attach with offset

- **WHEN** a squashfs image is attached with `readOnly=true` and an offset
- **THEN** the loop device has the read-only flag and the given offset

#### Scenario: Unexpected device path

- **WHEN** the finder returns a path outside `/dev/loop*`
- **THEN** an error is returned and nothing is attached

### Requirement: Cleanup on failure

If `LOOP_SET_STATUS64` fails after `LOOP_SET_FD` succeeded, the attacher SHALL clear the association with `LOOP_CLR_FD`, close the device and return the error.

#### Scenario: Status failure

- **WHEN** `LOOP_SET_STATUS64` returns an error
- **THEN** `LOOP_CLR_FD` is issued and the loop fd is closed

### Requirement: Device detach and autoclear

`Device.Detach` SHALL issue `LOOP_CLR_FD` and close the fd exactly once (repeat calls are no-ops, and a failed clear allows retry). `Device.SetAutoclear` SHALL read the status, set the autoclear flag and write it back, and be a no-op after detach.

#### Scenario: Idempotent detach

- **WHEN** `Detach` is called twice after success
- **THEN** the second call returns nil without issuing ioctls

### Requirement: Detach by path

`osimpl.LoopPathDetacher.DetachPath` SHALL open the device path and issue `LOOP_CLR_FD`.

#### Scenario: Disk mode pivot

- **WHEN** disk mode pivots
- **THEN** `/dev/loop0` is detached best-effort

### Requirement: Loop node bootstrap

Before the root image is attached, `enterchroot` SHALL mount `/proc` and `/dev` as needed and create `/dev/loop-control` (10:237) and `/dev/loop0`..`/dev/loop6` (major 7) nodes.

#### Scenario: Early boot

- **WHEN** enterchroot starts in a bare initramfs
- **THEN** loop device nodes exist before attach

### Requirement: Production consumers

The loop attacher SHALL be used by enterchroot for the root squashfs image and by bootstrap for the kernel squashfs; no third-party loop library SHALL be a dependency.

#### Scenario: Dependencies

- **WHEN** `go.mod` is inspected
- **THEN** it contains no `go-losetup` or similar loop library
