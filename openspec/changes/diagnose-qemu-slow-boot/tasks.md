## 1. Cheap data first

- [ ] 1.1 `QEMU_TIMEOUT: "1200"` (plus `QEMU_APPEND_EXTRA`) is set on the `qemu-integration-disk-mbr` CircleCI job on this branch; run it several times: does the slow guest always finish (slow) or sometimes never (hung)? (config done, runs pending)
- [x] 1.2 Add `QEMU_APPEND_EXTRA` support to all `run-qemu*.sh` scripts (the MBR CI job passes `loglevel=7 printk.time=1`); comparing kernel timestamps between a fast and a slow run is part of 4.1

## 2. Harness: report timeouts distinctly

- [x] 2.1 In each `run-qemu*.sh`, detect a timeout (`timeout` exit 124 or 137), print "QEMU timed out after ${TIMEOUT}s", print the last `K3OS_PHASE` marker if any, and exit 3
- [x] 2.2 Print a per-phase duration table when markers are present (pass or fail)
- [x] 2.3 Shell tests for the report helpers (`make test-qemu-scripts`), exercised end to end against a fake `qemu`

## 3. Phase markers (test mode only)

- [x] 3.1 Tests first: a phase logger records start/end events with injected clock; no-op default writes nothing
- [x] 3.2 `/dev/ttyS0` may not exist pre-chroot: sink is opened lazily and markers are buffered then flushed (no initramfs change; see design.md)
- [x] 3.3 Emit markers around: transferroot, enter-root, each `Bootstrapper.Run` step, each `rc.Run` sub-step (mounts, hotplug, modalias load, clock, loopback, hostname, resolv.conf), mode detection, mode handler, finalize
- [ ] 3.4 Confirm production runs (no `k3os.test_mode`) produce byte-identical log output (unit tests already assert a disabled tracer records nothing and leaves the environment untouched; confirm on a real non-test boot)

## 4. Diagnose and decide

- [ ] 4.1 Collect marker data from at least 10 MBR runs and 10 disk runs; identify the phase that differs
- [ ] 4.2 Record findings in design.md (decision log); if a code fix is warranted open a separate OpenSpec change for it
- [ ] 4.3 Set `QEMU_TIMEOUT` from the observed worst case plus margin (or leave it at 600s if the cause is fixed); remove temporary CI overrides
- [ ] 4.4 Run `make test` (Docker `golang:1` on macOS), `make lint`, and the three `make qemu-integration*` targets in CI
