## MODIFIED Requirements

### Requirement: Mount pool tracking

`ApplyTracked` SHALL record every successfully created creator that implements `Trackable` (i.e. `Mount`) in a `mount.Pool` in creation order, and SHALL NOT record failed or silently skipped mounts or non-mount creators; a nil pool SHALL behave like `Apply`. `Pool.UnmountAll(flags)` SHALL unmount recorded targets in reverse order, collect errors with `errors.Join` and empty the pool. `rc.MountPool` is the package-level pool used for the rc namespace. At the end of `rc.Run` the pool SHALL be persisted to a file under `/run/k3os` so that it survives the exec of `/sbin/init`, and a teardown entry point SHALL load that file and unmount the recorded mounts in reverse order, reporting but not aborting on individual failures. (Draft assumes option A in design.md.)

#### Scenario: Reverse unmount

- **WHEN** mounts A then B were recorded
- **THEN** `UnmountAll` unmounts B before A

#### Scenario: Failed mount

- **WHEN** a mount creator fails
- **THEN** it is not in the pool

#### Scenario: Pool survives exec

- **WHEN** `rc.Run` completes and init execs `/sbin/init`
- **THEN** the recorded mounts can be read back from the persisted file

#### Scenario: Teardown continues after an error

- **WHEN** one recorded mount fails to unmount during teardown
- **THEN** the remaining mounts are still attempted and the joined error is reported
