# virtualization-detection Specification

## Purpose

Defines hypervisor detection from DMI data, replacing the former `virt-what` shell-out. Implemented in `internal/virt` and consumed by the boot finalizer.

## Requirements

### Requirement: DMI detector

`virt.DMIDetector.Detect` SHALL read `sys_vendor`, `product_name` and `board_vendor` from `/sys/class/dmi/id/` (trimmed; unreadable files treated as empty) and return a single-element list using case-insensitive substring matching in this order: `sys_vendor` contains `QEMU` yields `kvm`; `sys_vendor` contains `Microsoft` and `product_name` contains `Virtual Machine` yields `hyperv`; `sys_vendor` contains `VMware` yields `vmware`; `innotek` in sys or board vendor, or `Oracle` in sys or board vendor together with `VirtualBox` in the product name, yields `virtualbox`; otherwise nil.

#### Scenario: QEMU

- **WHEN** `sys_vendor` is `QEMU`
- **THEN** the result is `["kvm"]`

#### Scenario: Hyper-V

- **WHEN** `sys_vendor` is `Microsoft Corporation` and `product_name` is `Virtual Machine`
- **THEN** the result is `["hyperv"]`

#### Scenario: Bare metal

- **WHEN** no rule matches or DMI files are missing
- **THEN** the result is empty with no error

### Requirement: Testable paths

The detector SHALL allow the DMI base path and file reader to be injected.

#### Scenario: Fixture directory

- **WHEN** a test sets `BasePath` to a temp directory
- **THEN** detection uses fixture files

### Requirement: Platform stub

On non-Linux builds `detect_unsupported.go` SHALL provide a stub detector whose `Detect` always returns nil with no error.

#### Scenario: macOS build

- **WHEN** the package is built on darwin
- **THEN** it compiles

### Requirement: Finalizer integration

The finalizer SHALL use `virt.NewDMIDetector().Detect` to choose guest-agent services (see boot-init-sequence).

#### Scenario: KVM guest

- **WHEN** the detector returns `kvm`
- **THEN** the `qemu-guest-agent` service is enabled in the boot runlevel
