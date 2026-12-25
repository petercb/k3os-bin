# os-abstraction-interfaces Specification

## Purpose

Defines the small interfaces in `internal/iface` that isolate OS effects from logic, and their production implementations in `internal/iface/osimpl`, enabling unit tests with mocks (testify) and compilation on non-Linux development hosts.

## Requirements

### Requirement: Interface set

`internal/iface` SHALL define `FileSystem`, `CommandRunner`, `ModuleLoader`, `SysctlApplier`, `Mounter` (Mount, ForceMount, Mounted), `Unmounter`, `TrackedMounter`, `HostnameSetter`, `BlockProber` (FindByLabel, ListDisks, ProbeFS), `LoopDetacher`, `LoopDevice`, `LoopAttacher`, `PartitionGrower`, `ClockSyncer`, `CmdlineParser`, plus `File` and `DirEntry` helper interfaces.

#### Scenario: Compile-time checks

- **WHEN** production types such as `loopdev.Attacher` or `diskutil.PartitionGrower` are used as interfaces
- **THEN** they satisfy the corresponding `iface` type

### Requirement: Dependency injection

Logic packages (`boot`, `bootstrap`, `modes`, `finalize`, `cc`, `hostname`, `ssh`, `writefile`, `shadow`, `mode`) SHALL receive OS capabilities through these interfaces or injected function fields rather than calling OS APIs directly, so they are unit-testable without privileges.

#### Scenario: Unit test with mocks

- **WHEN** a finalizer test provides mock FS, Mounter and Cmd
- **THEN** every finalization step can be exercised without touching the host

### Requirement: Production implementations

`osimpl` SHALL provide `OSFileSystem`, `ShellRunner` (including `RunShell` and `RunWithEnv`), `LinuxMounter` (backed by `internal/mount`), `LinuxModuleLoader` (`/proc/modules` and modprobe), `LinuxSysctlApplier` (writes under `/proc/sys`), `LinuxHostnameSetter`, `SysfsBlockProber`, `LoopPathDetacher`, `PartitionGrower` (alias of `diskutil.PartitionGrower`) and `RTCClockSyncer`.

#### Scenario: Default applier

- **WHEN** `cc.NewDefaultApplier` is created
- **THEN** it uses `OSFileSystem`, `ShellRunner`, `LinuxModuleLoader`, `LinuxSysctlApplier`, `LinuxMounter` and `LinuxHostnameSetter`

### Requirement: Non-Linux builds

For non-Linux targets `osimpl` SHALL provide stubs for Linux-only implementations that return an "unsupported" error, so the module builds on developer machines such as macOS.

#### Scenario: Darwin build

- **WHEN** `GOOS=darwin go build ./internal/iface/...` runs
- **THEN** it compiles and the stubs return errors when called

### Requirement: System path helpers

`internal/system` SHALL centralise persistent paths: `RootPath` (default `/k3os/system`), `LocalPath` (default `/var/lib/rancher/k3os`) and `StatePath` (default `/run/k3os`).

#### Scenario: Path join

- **WHEN** `system.StatePath("mode")` is called
- **THEN** it returns `/run/k3os/mode`
