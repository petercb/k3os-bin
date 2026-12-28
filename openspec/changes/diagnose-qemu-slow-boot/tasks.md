## 1. Cheap data first

- [x] 1.1 With `QEMU_TIMEOUT: "1200"` the MBR guest finished (needed ~590s) and passed: slow, not hung. The temporary override has been removed again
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

- [x] 4.1 Marker data from three traced runs (live, disk, MBR) all point at `rc.hotplug.modaliases` (171–585s, versus ~6s for the rest of init); no further runs needed to identify the phase
- [x] 4.2 Findings recorded in design.md; the fix is the separate change `speed-up-modalias-loading`
- [x] 4.3 Temporary diagnostic overrides removed. Stopgap agreed with the owner: `QEMU_TIMEOUT` 900s (`no_output_timeout` 20m) on all three QEMU jobs until `speed-up-modalias-loading` lands
- [ ] 4.4 Run `make test` (Docker `golang:1` on macOS), `make lint`, and the three `make qemu-integration*` targets in CI
