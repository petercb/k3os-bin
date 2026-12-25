## Context

The `adopt-uinit-flags-pattern` work (commit 394995d) added `flagsource` with
`CmdlineSource`, `FileSource`, `EnvSource` and `Merge`. No non-test file
imports it. `internal/config` has its own `flags_reader.go` that reads a flags
file in a different format.

## Decision (OPEN — needs owner input)

| Option | Effect |
|--------|--------|
| A. Delete `flagsource` (recommended) | Removes dead code and an overlapping concept; the config flags reader already covers the real use case. |
| B. Wire it in | Needs an identified consumer first (for example merging args for a subcommand at init, as u-root's `uinit` does). No such consumer exists today, so this would be new behaviour. |

Before choosing A, confirm with the owner that no out-of-tree or planned
consumer (the K3OS rootfs, scripts) relies on the file format.

## Risks

- Deleting loses the tested building blocks if a consumer appears later; they
  remain in git history.
