## Context

Evidence gathered from CircleCI (jobs of workflow `c2d38369…` and 28 recent
workflows):

- Failed run `72ded496…`: step 105 ran 10m08s, exit 2. Serial log contains only
  SeaBIOS/iPXE output and two kernel lines (`[1.58] kvm_intel…`,
  `[3.58] it87_wdt…`), then nothing.
- Passing rerun `e4e68fe5…`: guest `[501.05] reboot: Power down`. Guest log
  timestamps use host wall-clock time (`-rtc base=utc,clock=rt`); init's first
  line is at 16:02:34Z, two seconds before power-off, so ~495s elapsed before
  it. Live and plain-disk guests show the same shape with ~130–150s.
- All runs, fast or slow, use TCG (`KVM not available`), so KVM is not the
  discriminator.
- Ruled out: `crypto/rand` blocking (only used in finalize, which the rescue
  path never reaches); the disk handler and partition grow (their log lines
  span ~75ms).
- Early init output is lost: before `ConsoleRedirect` stderr is not wired to the
  console in the test initramfs, and the earlier attempt to log to `/dev/kmsg`
  was reverted (#50) as unreliable.

## Goals / Non-Goals

**Goals:** make the slow phase observable; distinguish timeout from crash;
decide fix versus timeout based on data.

**Non-Goals:** changing production boot behaviour; switching CI to KVM (not
available on these executors); guessing at a fix before the data exists.

## Decisions

- **Phase markers go to `/dev/ttyS0` directly in test mode**, like the
  verifier does, rather than through stdout/stderr or `/dev/kmsg`.
  Open question to verify first: pre-chroot there may be no `/dev/ttyS0`
  (devtmpfs is mounted later). If so, either mknod the node in the test
  initramfs (`build-initramfs.sh`) or buffer markers in memory and flush them
  once `/dev` exists, recording uptime (`/proc/uptime` or monotonic clock) at
  capture time. Prefer the initramfs node; it is test-only and has no effect
  on production.
- **Gate on `k3os.test_mode`** so production output is unchanged. Implement as a
  small injected `PhaseLogger`/hook (interface in `internal/iface` if shared
  across packages) with a no-op default, so unit tests can assert the markers
  without a serial device.
- **Marker format:** one line per boundary, e.g.
  `K3OS_PHASE name=<phase> event=<start|end> uptime=<seconds.fraction>`, easy to
  grep and diff between fast and slow runs. Parsed by the harness script to
  print a per-phase duration table on every run (pass or fail).
- **Timeout reporting:** the script checks `QEMU_EXIT` (137 means killed by
  `timeout`), prints the last phase marker seen (the phase the guest was in
  when killed) and exits with code 3. Exit 2 keeps meaning "no results but QEMU
  exited on its own".
- **Timeout value** stays 600s until the data is in. Afterwards either fix the
  slow phase or set the cap from observed worst case plus margin, and say so in
  the spec scenario.

## Risks / Trade-offs

- Extra serial output slows the TCG guest slightly; markers are few (~30 lines).
- A `/dev/ttyS0` node created in the initramfs could mask a real missing-device
  bug later; the verifier already falls back to stdout, so keep that fallback.
- If the slow step is inside a third-party call with no hook point, phase
  granularity may stop at that call; use sub-step markers around it.
