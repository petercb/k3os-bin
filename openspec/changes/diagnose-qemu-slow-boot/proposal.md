## Why

`qemu-integration-disk-mbr` fails intermittently in CircleCI. Of 18 runs since
12 Dec, 4 failed, always at ~660s: the 600s `timeout` in
`integration/qemu/run-qemu-disk-mbr.sh` killed QEMU before the guest produced
results. The test is slow even when it passes (guest uptime 501s at power-off,
about 100s under the cap; 9 of 18 runs took 539s or more). The same suite's
live job takes 160–300s and the plain disk job mostly 140–280s, so the MBR
scenario is distinctly slower and sometimes crosses the cap.

The cause is unknown. The guest logs nothing to the serial console during
transferroot, enter-root, bootstrap and `rc.Run`; init's first serial log line
("detecting boot mode") appears only ~2s before power-off in a passing run. A
slow guest and a hung guest are indistinguishable in the current logs, and a
timeout is reported with the same exit code (2, "no test results") as a guest
that crashed.

## What Changes

- Make timeouts self-describing: the harness scripts report "QEMU timed out
  after Ns" (QEMU exit 137 from `timeout --signal=KILL`) and exit with a
  distinct code, separate from "no results found".
- In test mode, emit timestamped phase markers (uptime at start and end of
  pre-chroot relocation, enter-root, each bootstrap step, `rc.Run` and its
  sub-steps, mode detection, mode handler, finalize) to the serial console so
  the slow phase is visible.
- Allow the kernel command line to be extended from the environment
  (e.g. `QEMU_APPEND_EXTRA="loglevel=7 printk.time=1"`) so CI or a developer
  can get kernel timestamps without editing scripts.
- Use the new data to find the cause of the extra ~6 minutes in the MBR
  scenario, then fix it or, if it is inherent TCG slowness, set an evidence-based
  timeout. Do not raise the cap blindly.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `qemu-integration-testing`: adds requirements for phase-timing output on the
  serial console and for distinguishing a timeout from other failures.

## Impact

`integration/qemu/run-qemu*.sh`, `internal/boot/testmode` and the `main.go`
test-mode wiring (and possibly `internal/boot`, `internal/boot/bootstrap`,
`internal/cli/rc` for phase markers), `.circleci/config.yml` (diagnostic
environment for the MBR job), and `openspec/specs/qemu-integration-testing/spec.md`.
Production (non-test-mode) behaviour and log output must not change.
