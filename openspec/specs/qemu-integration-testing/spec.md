# qemu-integration-testing Specification

## Purpose

Defines the QEMU-based boot integration tests and the in-binary test-mode verifier they rely on, plus the Docker e2e CLI tests. Implemented in `internal/boot/testmode`, `integration/qemu/`, `e2e/`, the `Makefile` and `.circleci/config.yml`.

## Requirements

### Requirement: Test mode activation

When `k3os.test_mode` is present on the kernel command line, the post-chroot init SHALL run the full init sequence (bootstrap, mode detection, mode handler, finalization) but replace the final exec of `/sbin/init` and the rescue function with a verifier that prints results and powers the machine off.

#### Scenario: Normal completion

- **WHEN** finalization succeeds in test mode
- **THEN** verification runs and QEMU is powered off instead of exec'ing `/sbin/init`

#### Scenario: Phase failure

- **WHEN** a phase fails and init would drop to rescue
- **THEN** the verifier still runs so results are produced

### Requirement: Structured results on serial

The verifier SHALL write JSON between the delimiter lines `---TEST_RESULTS_START---` and `---TEST_RESULTS_END---`, to `/dev/ttyS0` when it can be opened and stdout otherwise. The JSON SHALL contain `passed`, `summary` (`N/M checks passed`) and phases `bootstrap`, `mode_detection`, `mode_execution` and `finalization`, each with named checks (`name`, `passed`, `detail`).

#### Scenario: Output format

- **WHEN** verification completes
- **THEN** the serial log contains the delimiters around a JSON document with the four phases

### Requirement: Verified checks

The verifier SHALL check that `/proc` is mounted and `/etc` is populated (bootstrap), that a mode file exists (mode detection), the mode-specific target (disk mode: `/run/k3os/target/k3os/system` exists; live/install/shell: `/.base/k3os` exists, with a soft pass when there is no boot media; local: none), the disk-mode `pivot_root` marker `/.root` (soft pass when `k3os.mode=` is set on the command line), that `/run/k3os` and its mode file exist, that the mode equals `k3os.test_expected_mode` when given, and that a hostname is set.

#### Scenario: Expected mode

- **WHEN** the command line has `k3os.test_expected_mode=disk` and the detected mode differs
- **THEN** the `expected_mode` check fails

### Requirement: QEMU scenarios and harness

The repository SHALL provide `make` targets `qemu-integration` (initramfs boot, default mode path), `qemu-integration-disk` (GPT-partitioned `K3OS_STATE` disk image) and `qemu-integration-disk-mbr` (MBR-partitioned disk image exercising MBR growth), built from scripts in `integration/qemu/` that download the k3os kernel (version from `KERNEL_VERSION`, default in the Makefile), build a test initramfs containing the freshly built binary, boot QEMU with a timeout (`QEMU_TIMEOUT`), capture the serial log, and parse results. Script exit status SHALL be 0 when tests pass, 1 when they fail and 2 when no results are found.

#### Scenario: MBR disk

- **WHEN** `make qemu-integration-disk-mbr` runs
- **THEN** a disk with an MBR table and a `growpart` marker is booted, disk mode grows the partition and filesystem, and the test results report success

### Requirement: CI execution

CircleCI SHALL run the three QEMU jobs and the e2e job, storing the serial logs as artifacts.

#### Scenario: CI artifacts

- **WHEN** a QEMU job finishes
- **THEN** its serial output log is stored as an artifact

### Requirement: Docker e2e CLI tests

`make e2e` SHALL build `e2e/Dockerfile.e2e` and run tests tagged `e2e` that exercise the built binary's CLI (version, help, config help, config dump, upgrade help, invalid command, root requirement).

#### Scenario: Non-root config

- **WHEN** the e2e suite runs `k3os config` as non-root
- **THEN** it fails with a root-required error
