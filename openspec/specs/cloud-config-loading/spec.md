# cloud-config-loading Specification

## Purpose

Defines how k3OS builds a single `CloudConfig` from multiple sources and decodes it. Implemented in `internal/config`.

## Requirements

### Requirement: Source order and precedence

`config.ReadConfig` SHALL read sources in this order, with later sources overriding earlier ones on conflict: system config (`/k3os/system/config.yaml`), kernel command line (`/proc/cmdline`), flags file (`/run/k3os/config.flags`), local config (`/var/lib/rancher/k3os/config.yaml`), cloud-config data-source output (`/run/config/local_hostname` and `/run/config/ssh/authorized_keys`), user data (`/run/config/userdata`), then each file in `/var/lib/rancher/k3os/config.d/` in directory order.

#### Scenario: Override

- **WHEN** both the system config and a `config.d` file set `hostname`
- **THEN** the `config.d` value wins

#### Scenario: Missing sources

- **WHEN** a source file does not exist
- **THEN** it is skipped without error

### Requirement: Merge and decode

Sources SHALL be parsed to maps, key-normalised (camelCase to snake_case, lower-cased), deep-merged with `dario.cat/mergo` using override semantics, and decoded into `CloudConfig` with `go-viper/mapstructure/v2` using the `json` tag, weakly typed input, and a custom name matcher that tolerates case, underscores, and singular/plural (`s`/`es`) differences. Decoding SHALL start from a result whose `K3OS.Install` is non-nil.

#### Scenario: Naming tolerance

- **WHEN** a source uses `sshAuthorizedKeys` or `ssh_authorized_key`
- **THEN** it populates `SSHAuthorizedKeys`

#### Scenario: Wifi aliases

- **WHEN** a wifi entry uses `pass` or `password`
- **THEN** it populates `Passphrase`

#### Scenario: Weak typing

- **WHEN** a numeric or bool-like scalar is supplied where a string is expected
- **THEN** it is converted rather than rejected

### Requirement: Kernel command line source

Command line tokens SHALL be split on whitespace honouring double quotes; `key=value` tokens SHALL be expanded by dot notation into nested maps (e.g. `k3os.password=x`), tokens without `=` SHALL have value `true`, and a repeated key SHALL accumulate values into a list.

#### Scenario: Nested key

- **WHEN** the command line contains `k3os.server_url=https://x`
- **THEN** the merged config has `k3os.server_url` set

#### Scenario: Repeated key

- **WHEN** `k3os.modules=a k3os.modules=b` is present
- **THEN** the value is the list `[a, b]`

### Requirement: Flags file source

The flags file SHALL be read line by line, ignoring blank lines and `#` comments; each line is `key[=value]` with dot-notation expansion as for the command line, values MAY be Go-quoted strings, and a missing value is `true`. A missing file SHALL yield no data.

#### Scenario: Quoted value

- **WHEN** a line is `k3os.token="a b"`
- **THEN** the value is `a b`

### Requirement: User data handling

User data containing a NUL byte SHALL be written as a base64-encoded write_files entry; user data beginning with `#!` SHALL be written as a plain write_files entry; in both cases the file is `/run/k3os/userdata` (owner root, mode 0700) and a `runcmd` of `source /run/k3os/userdata` is added. Any other user data SHALL be parsed as YAML.

#### Scenario: Script user data

- **WHEN** user data starts with `#!`
- **THEN** it is converted into a write_files entry plus a runcmd

### Requirement: Cloud-config data-source files

The data-source reader SHALL map `/run/config/local_hostname` to `hostname` and each non-blank line of `/run/config/ssh/authorized_keys` to `ssh_authorized_keys`.

#### Scenario: Authorized keys

- **WHEN** the authorized_keys file has two non-blank lines
- **THEN** both are added to `ssh_authorized_keys`

### Requirement: Config output and environment export

`config.Write` SHALL serialise a `CloudConfig` as YAML (omitting the `k3os.install` section) and `config.ToEnv` SHALL flatten a `CloudConfig` into upper-cased `KEY=value` entries with nested keys joined by `_`.

#### Scenario: Dump

- **WHEN** `k3os config --dump` runs
- **THEN** the merged configuration, without install settings, is printed as YAML to stdout

### Requirement: File permission parsing

`File.Permissions()` SHALL default to 0644 when unset and otherwise parse the string as octal, returning an error if it is not valid octal.

#### Scenario: Invalid permissions

- **WHEN** permissions is `rwx`
- **THEN** an "unable to parse file permissions" error is returned
