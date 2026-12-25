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
  verifier does, rather than through stdout/stderr or `/dev/kmsg`. The device
  may not exist yet pre-chroot (devtmpfs is mounted later), so the sink is
  opened lazily: markers are kept in memory and written, in order, as soon as
  the open succeeds (on any later marker, or on the explicit flush before the
  verifier prints results). Each marker carries its own capture-time uptime
  (`CLOCK_BOOTTIME`, the kernel log's time base), so late writing loses nothing.
  No initramfs change is needed. The device is opened `O_NOCTTY` so it never
  becomes PID 1's controlling terminal.
- **Process-wide tracer in a new `internal/phase` package**, not an injected
  interface. Markers are placed in six packages and across three process
  images, so threading a dependency through every constructor would be far
  more invasive than the feature warrants. Tests inject the clock and
  environment into a `Tracer` instance and use `phase.Disable` to reset the
  global; tests that touch the global are not `t.Parallel`.
- **Markers survive the init re-execs through the environment.** The init
  binary execs itself three times (transferroot, enter-root, `/init`);
  a `K3OS_PHASE_LOG` variable mirrors the recorded markers so each new process
  continues the same list. `phase.Resume` enables tracing in a child only when
  that variable is present, so a production process never turns it on.
- **Gate on test mode** (`main.setupPhaseTrace`). Disabled, every call is a
  no-op and the environment is untouched, so production output is unchanged.
  Two triggers: `k3os.test_mode` read from `/proc/cmdline`, and the
  `K3OS_PHASE_TRACE` environment variable. The first CI run on this branch
  produced no markers at all, because `initrd()` checked the command line
  before `postChroot()` mounted `/proc`. Fixes: re-check right after the proc
  mount, and have the scripts pass `K3OS_PHASE_TRACE=1` on the kernel command
  line (the kernel gives dot-free `NAME=value` arguments to init as
  environment variables, so it works before `/proc` exists and so also covers
  the pre-chroot phases).
- **Marker format:** one line per boundary, e.g.
  `K3OS_PHASE name=<phase> event=<start|end> uptime=<seconds.fraction>`, easy to
  grep and diff between fast and slow runs. Parsed by the harness script to
  print a per-phase duration table on every run (pass or fail).
- **Timeout reporting:** the script checks `QEMU_EXIT` for 124 or 137 and
  prints the last phase marker seen (the phase the guest was in when killed),
  then exits with code 3. GNU `timeout --signal=KILL` reports **124** when it
  times out; 137 (128+SIGKILL) only appears when the command itself was killed,
  so both are treated as a timeout. (Found by running the scripts against a fake
  `qemu`; the spec first said 137.) Exit 2 keeps meaning "no results but QEMU
  exited on its own".
- **Timeout value** stays 600s until the data is in. Afterwards either fix the
  slow phase or set the cap from observed worst case plus margin, and say so in
  the spec scenario.

## Risks / Trade-offs

- **Whether `/proc` exists pre-chroot is still unverified**, which is why the
  environment trigger exists. The first post-chroot marker's uptime is also the
  total time spent before it, which separates "slow before bootstrap" from
  "slow inside it" even if some pre-chroot markers are missing.
- Markers are mirrored into the process environment (a few KB). Only in test
  mode.
- Extra serial output slows the TCG guest slightly; markers are few (~30 lines).
- A `/dev/ttyS0` node created in the initramfs could mask a real missing-device
  bug later; the verifier already falls back to stdout, so keep that fallback.
- If the slow step is inside a third-party call with no hook point, phase
  granularity may stop at that call; use sub-step markers around it.

## Decision log

### Diagnosis (2026-12-25)

Phase markers from three CI runs (live, disk, MBR; commit `0d7a425`) show the
slow guest is dominated by one step, `rc.hotplug.modaliases`, which loads
kernel modules for every cold-plug device:

| Job | `rc.hotplug.modaliases` (s) | all of `init.bootstrap` (s) | job total |
|-----|-----------------------------|-----------------------------|-----------|
| live | 170.9 | 171.2 | 3m50s |
| disk | 450.9 | 451.2 | 8m40s |
| MBR | 584.7 | 585.0 | 11m00s |

Everything else in init (pre-chroot, other bootstrap steps, mode detection,
mode handler, finalize) takes about 6 seconds in total. Pre-chroot is also
fast: `postchroot.start` is at 4.3–5.9s uptime in every run.

Conclusions:

- The guests are **slow, not hung**. With the temporary 1200s cap the MBR guest
  needed ~590s and passed; at the original 600s cap such a run sits right at the
  limit, and one that is slightly slower fails. That is the whole flake.
- It is **not MBR-specific**. The live job also hit the 600s cap once during
  this investigation (no markers: it ran on the build before tracing worked).
  MBR fails most because its runs are the slowest in practice, and the plain
  disk job was seen at 553s, also close to the limit.
- Root cause: per-alias `modprobe.Load` in `pault.ag/go/modprobe` walks the
  module tree and ELF-parses every module for each alias that is not found by
  filename. Tracked in the separate change `speed-up-modalias-loading`, which is
  the real fix. Cause and options are in that change.
- Ruled out earlier: KVM availability, `crypto/rand`, the disk handler and
  partition grow, pre-chroot work.

Decision (owner): raise `QEMU_TIMEOUT` to 900s on all three QEMU jobs (with
`no_output_timeout` 20m) as a stopgap until `speed-up-modalias-loading` lands.
The temporary 1200s / `loglevel=7` diagnostic settings were removed again.

### Tooling bugs found while diagnosing

- Tracing never turned on in the first CI run because `/proc/cmdline` was read
  before `/proc` was mounted; fixed with the `K3OS_PHASE_TRACE` trigger and a
  re-check after the proc mount.
- Each re-exec'd process re-wrote the whole inherited marker history; fixed by
  carrying a flushed-line count in `K3OS_PHASE_FLUSHED`.
- `print_phase_table` collapsed repeated phase names (disk mode runs the init
  phases twice); it now prints one row per occurrence.
