# install-wizard Specification

## Purpose

Defines the interactive `k3os install` workflow: collecting install or server/agent configuration from the terminal and then either handing off to the external installer or writing and applying configuration. Implemented in `internal/cliinstall`, `internal/questions`, `internal/util/prompt.go` and `internal/cli/install`.

## Requirements

### Requirement: Install command entry

The `install` subcommand SHALL fail with "must be run as root" when the effective UID is not 0, and otherwise SHALL run `cliinstall.Run`. The command SHALL be hidden from help when the boot mode is `local`.

#### Scenario: Non-root invocation

- **WHEN** `k3os install` runs as a non-root user
- **THEN** it exits with an error and prompts nothing

### Requirement: Operation selection

`Ask` SHALL read the current boot mode. In mode `install` it SHALL take the install path. In mode `live-server` or `live-agent` it SHALL take the server/agent path without prompting. In any other mode it SHALL prompt "Choose operation" with the options "Install to disk" (default) and "Configure server or agent".

#### Scenario: Install mode

- **WHEN** the boot mode is `install`
- **THEN** the install questions are asked and no operation prompt is shown

#### Scenario: Live-agent mode

- **WHEN** the boot mode is `live-agent`
- **THEN** the server/agent path is taken without an operation prompt

### Requirement: Install questions

`AskInstall` SHALL return immediately when `k3os.install.silent` is set. Otherwise it SHALL ask, in order, for the target device, the config URL, and, only when no config URL is set, GitHub SSH users, the `rancher` password, WiFi networks and server/agent settings. Each question SHALL be skipped when its answer is already present in the merged configuration.

#### Scenario: Silent install

- **WHEN** `k3os.install.silent` is true
- **THEN** no questions are asked

#### Scenario: Config URL supplied

- **WHEN** the user provides a cloud-init config URL
- **THEN** the GitHub, password, WiFi and server/agent questions are not asked

#### Scenario: Pre-answered device

- **WHEN** `k3os.install.device` is already set
- **THEN** the device question is skipped

### Requirement: Target device selection

When no device is configured, the wizard SHALL list disks through `iface.BlockProber.ListDisks` (default `osimpl.SysfsBlockProber`), prompt with "Installation target. Device will be formatted", have no default, and set the device to `/dev/<selected name>`.

#### Scenario: Disk chosen

- **WHEN** the user selects the second of two listed disks `sda` and `sdb`
- **THEN** the install device is `/dev/sdb`

### Requirement: Credentials and access questions

The password question SHALL be skipped when SSH authorized keys or a password already exist; otherwise it SHALL prompt for the `rancher` password with masked input and confirmation until both entries match, and store a SHA-512 crypt hash from `shadow.HashPassword` in `k3os.password` — never plaintext. The GitHub question SHALL be skipped under the same condition and otherwise append `github:<user>` entries to the SSH authorized keys, one per comma-separated user. The WiFi question SHALL be skipped when WiFi networks exist and otherwise loop collecting name and passphrase while the user wants another network.

#### Scenario: Password mismatch

- **WHEN** the two password entries differ
- **THEN** the prompt repeats and nothing is stored

#### Scenario: Password stored hashed

- **WHEN** the user enters matching passwords
- **THEN** `k3os.password` begins with `$6$`

#### Scenario: GitHub users

- **WHEN** the user enters "alice, bob"
- **THEN** the SSH authorized keys gain `github:alice` and `github:bob`

### Requirement: Server or agent questions

`AskServerAgent` SHALL be skipped when `k3os.server_url` is set. Otherwise the wizard SHALL decide the role: `live-server` mode means server, `live-agent` mode or a configuration that has both server URL and token means agent, and anything else prompts "Run as server or agent?" with server as the default. A server SHALL be asked for an optional token. An agent SHALL be asked for a required server URL and then a required token.

#### Scenario: Agent role

- **WHEN** the user picks agent
- **THEN** the server URL and a non-empty token are collected

#### Scenario: Server token optional

- **WHEN** the user picks server and enters an empty token
- **THEN** the token stays empty and the wizard continues

### Requirement: Install execution

When the install path was chosen, the wizard SHALL print the install configuration and, unless `silent`, ask for confirmation (default no); declining SHALL abort without error. If no config URL is set it SHALL write the remaining configuration, without the install section, to a temporary file, set the config URL to it, and remove the file afterwards. It SHALL then run `/usr/libexec/k3os/install` with the install configuration exported as environment variables and stdio attached to the terminal.

#### Scenario: Declined confirmation

- **WHEN** the user answers no at "Continue?"
- **THEN** the installer is not run and no error is returned

#### Scenario: Generated config URL

- **WHEN** no config URL was provided
- **THEN** the installer runs with the config URL pointing at a temporary file that is deleted after it exits

### Requirement: Server/agent configuration

When the server/agent path was chosen, the wizard SHALL serialise the configuration (excluding the install section) to the system config file, falling back to the local config file when that cannot be created, and then run the install-phase cloud-config apply.

#### Scenario: System config not writable

- **WHEN** creating the system config file fails
- **THEN** the configuration is written to the local config file and applied

### Requirement: Prompt primitives

`internal/questions` SHALL provide prompts that re-ask on empty required input (using the default when one exists), parse numbered selections of 1..N and re-ask on invalid or out-of-range numbers, return the first option without prompting when only one exists, and accept only `y`/`n` (case-insensitive) for booleans. Prompt output SHALL go to stdout when it is a TTY and to stderr otherwise. Password entry SHALL mask input with `*`, support backspace, treat Ctrl-C as "interrupted", and reject input over 512 bytes.

#### Scenario: Invalid selection

- **WHEN** the user types "9" for a 3-option menu
- **THEN** a range message is shown and the prompt repeats

#### Scenario: Non-TTY output

- **WHEN** stdout is not a terminal
- **THEN** prompt text is written to stderr
