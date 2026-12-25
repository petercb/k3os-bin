# cmdline-and-flags Specification

## Purpose

Defines kernel command line parsing (backed by u-root) and the generic multi-source flag/argument merging helper. Implemented in `internal/cmdline` and `internal/flagsource`.

## Requirements

### Requirement: Cmdline parser interface

`iface.CmdlineParser` SHALL expose `Flag(name)`, `Contains(name)`, `Consoles()` and `Raw()`. `cmdline.New()` SHALL return a parser backed by `github.com/u-root/u-root/pkg/cmdline` reading `/proc/cmdline`; `cmdline.NewFromString(raw)` SHALL return a parser over a given string for tests.

#### Scenario: Flag lookup

- **WHEN** the command line is `k3os.mode=disk`
- **THEN** `Flag("k3os.mode")` returns `("disk", true)`

#### Scenario: Presence flag

- **WHEN** the command line contains `rescue`
- **THEN** `Contains("rescue")` is true

### Requirement: String parser normalisation

`NewFromString` SHALL split on whitespace honouring quoted segments, treat a bare token as value `1`, and make each key available under both its original spelling and a form with `-` replaced by `_`.

#### Scenario: Dash/underscore

- **WHEN** the string contains `k3os.fallback-mode=live`
- **THEN** `Flag("k3os.fallback_mode")` and `Flag("k3os.fallback-mode")` both return `live`

### Requirement: Consumers use the interface

Mode detection, init debug detection, finalizer TTY discovery, enterchroot debug detection and test-mode activation in `main` SHALL obtain command line data through `iface.CmdlineParser` (or equivalent u-root-backed parsing) rather than ad hoc reads of `/proc/cmdline`. Exceptions are the cloud-config command line reader in `internal/config`, which needs dot-notation expansion (see cloud-config-loading), and the test-mode verifier, which reads `/proc/cmdline` itself.

#### Scenario: Mocking

- **WHEN** a test supplies a mock `CmdlineParser`
- **THEN** mode detection uses its values

### Requirement: Flag sources

The `flagsource` package SHALL provide `Source` implementations returning argument slices: `CmdlineSource` (value of a command line flag split with shlex), `FileSource` (one Go-quoted string per line, skipping blank and `#` lines, error on invalid quoting with line number, nothing when the file is absent) and `EnvSource` (environment variable split with shlex). `Merge` SHALL concatenate the arguments of its sources in the order given, aborting on the first error.

#### Scenario: Merge order

- **WHEN** a file source and an env source are merged in that order
- **THEN** file arguments precede environment arguments

#### Scenario: Missing file

- **WHEN** the file source's path does not exist
- **THEN** it yields no arguments and no error

#### Scenario: Bad quoting

- **WHEN** a file line is not a valid Go-quoted string
- **THEN** the error names the line number

### Requirement: Config flags file format

The cloud-config flags file (`/run/k3os/config.flags`) SHALL use `key[=value]` lines (see cloud-config-loading) and SHALL remain distinct from the `FileSource` quoted-argument format.

#### Scenario: Format difference

- **WHEN** both readers see the line `k3os.token=abc`
- **THEN** the config reader sets `k3os.token` while `FileSource` rejects it as not Go-quoted
