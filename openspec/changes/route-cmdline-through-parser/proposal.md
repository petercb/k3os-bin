## Why

The kernel command line is meant to be read through `iface.CmdlineParser`
(u-root backed, mockable). Two places still read `/proc/cmdline` themselves:
the cloud-config command-line reader in `internal/config`
(`cmdlineFile = "/proc/cmdline"`) and the QEMU test-mode verifier in
`internal/boot/testmode`. The spec lists both as exceptions, which keeps the
inconsistency alive. (Correction to an earlier note: `finalize/ttys.go` already
uses `Cmdline.Raw()` and is not an exception.)

## What Changes

- `internal/config`: obtain the raw command line from `CmdlineParser.Raw()`
  (injected, default the proc parser) and keep the existing dot-notation
  expansion on top of it. Tests then no longer need to override the
  `cmdlineFile` constant/path.
- `internal/boot/testmode`: leave as is. The verifier deliberately inspects the
  system independently of the code under test; document that rationale in the
  spec instead of changing it. (Owner may overrule — see design.md.)

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cmdline-and-flags`: `Consumers use the interface` drops the cloud-config
  reader exception and states the test-mode verifier's independence as the one
  deliberate exception.

## Impact

`internal/config/read.go`, `internal/config/cmdline_reader.go` and tests,
`openspec/specs/cmdline-and-flags/spec.md`. Reader precedence and parsing
output must not change.
