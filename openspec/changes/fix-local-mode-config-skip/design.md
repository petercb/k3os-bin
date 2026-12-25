## Context

Order in `boot.Init.Run`: bootstrap (steps incl. `SetupConfig`) → mode
detection → mode handler → finalize. `SetupConfig` is the last bootstrap step.
In local mode the system boots from `/sbin/init` on an installed disk, where
the initrd phase (`InitApply`) arguably should not run again — but that is
unverified and today it does run.

## Options (OPEN — needs owner input)

| Option | Effect |
|--------|--------|
| A. Remove the dead branch (recommended) | Behaviour-neutral. Spec and code match reality. |
| B. Make local mode skip initrd config | Behaviour change: needs the mode known before bootstrap's config step (for example reading `k3os.mode`/existing `/run/k3os/mode`, or splitting `SetupConfig` out of bootstrap to run after detection). Risky in boot-critical code; needs QEMU coverage for local mode. |

Before choosing A, compare against the original k3OS `overlay/init`
(`libexec/k3os/bootstrap`) to confirm whether the shell version ran
`k3os config --initrd` in local mode. If it did not, B is the faithful port
and this change should be reframed as a bug fix.

## Decision log

Not yet decided.
