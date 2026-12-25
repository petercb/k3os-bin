## ADDED Requirements

### Requirement: Phase timing on serial

When test mode is requested (`k3os.test_mode` on the kernel command line, or `K3OS_PHASE_TRACE` in init's environment, which the QEMU harness scripts set by putting `K3OS_PHASE_TRACE=1` on the kernel command line so that it works before `/proc` is mounted), init SHALL write one `K3OS_PHASE name=<phase> event=<start|end> uptime=<seconds>` line to the serial console at the start and end of each boot phase: pre-chroot relocation, enter-root, each bootstrap step, each `rc.Run` sub-step, mode detection, the mode handler and finalization. Without `k3os.test_mode` init SHALL NOT emit these lines. The QEMU harness scripts SHALL print a per-phase duration table derived from these lines after every run, whether it passed or failed.

#### Scenario: Slow phase visible

- **WHEN** a test-mode boot spends most of its time in one bootstrap step
- **THEN** the serial log shows that step's start and end markers with the elapsed uptime between them

#### Scenario: Production boot

- **WHEN** the kernel command line has neither `k3os.test_mode` nor `K3OS_PHASE_TRACE`
- **THEN** no `K3OS_PHASE` lines are written

### Requirement: Timeout reporting

Each QEMU harness script SHALL report a QEMU run stopped by its `timeout` (exit status 124, or 137 when the process was killed) as "QEMU timed out after N seconds", SHALL print the last `K3OS_PHASE` marker found in the serial log (or state that none was found), and SHALL exit with status 3. Exit status 2 SHALL be reserved for a run where QEMU exited on its own but no test results were found.

#### Scenario: Guest too slow

- **WHEN** the guest has not powered off when the timeout expires and `timeout` exits 124
- **THEN** the script prints the timeout message and the last phase marker and exits 3

#### Scenario: Guest crashed

- **WHEN** QEMU exits by itself without printing `---TEST_RESULTS_START---`
- **THEN** the script exits 2 and prints the tail of the serial log

### Requirement: Kernel command line extension

Each QEMU harness script SHALL append the contents of the `QEMU_APPEND_EXTRA` environment variable, when set, to the kernel command line it passes to QEMU.

#### Scenario: Kernel timestamps

- **WHEN** `QEMU_APPEND_EXTRA="loglevel=7 printk.time=1"` is exported before `make qemu-integration-disk-mbr`
- **THEN** the guest boots with those parameters in addition to the defaults
