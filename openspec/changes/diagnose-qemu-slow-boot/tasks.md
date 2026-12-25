## 1. Cheap data first

- [ ] 1.1 Temporarily set `QEMU_TIMEOUT: "1200"` for the `qemu-integration-disk-mbr` CircleCI job on a branch and run it several times: does the slow guest always finish (slow) or sometimes never (hung)?
- [ ] 1.2 Add `QEMU_APPEND_EXTRA` support to all `run-qemu*.sh` scripts; run the MBR job with `loglevel=7 printk.time=1` and compare kernel timestamps between a fast and a slow run

## 2. Harness: report timeouts distinctly

- [ ] 2.1 In each `run-qemu*.sh`, detect QEMU exit 137, print "QEMU timed out after ${TIMEOUT}s", print the last `K3OS_PHASE` marker if any, and exit 3
- [ ] 2.2 Print a per-phase duration table when markers are present (pass or fail)

## 3. Phase markers (test mode only)

- [ ] 3.1 Tests first: a phase logger records start/end events with injected clock; no-op default writes nothing
- [ ] 3.2 Verify whether `/dev/ttyS0` exists pre-chroot in the test initramfs; add a device node in `build-initramfs.sh` or buffer-and-flush (see design.md)
- [ ] 3.3 Emit markers around: transferroot, enter-root, each `Bootstrapper.Run` step, each `rc.Run` sub-step (mounts, hotplug, modalias load, clock, loopback, hostname, resolv.conf), mode detection, mode handler, finalize
- [ ] 3.4 Confirm production runs (no `k3os.test_mode`) produce byte-identical log output

## 4. Diagnose and decide

- [ ] 4.1 Collect marker data from at least 10 MBR runs and 10 disk runs; identify the phase that differs
- [ ] 4.2 Record findings in design.md (decision log); if a code fix is warranted open a separate OpenSpec change for it
- [ ] 4.3 Set `QEMU_TIMEOUT` from the observed worst case plus margin (or leave it at 600s if the cause is fixed); remove temporary CI overrides
- [ ] 4.4 Run `make test` (Docker `golang:1` on macOS), `make lint`, and the three `make qemu-integration*` targets in CI
