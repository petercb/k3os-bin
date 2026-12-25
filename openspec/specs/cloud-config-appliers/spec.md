# cloud-config-appliers Specification

## Purpose

Defines the phase-based applier chains that act on a loaded `CloudConfig`. Implemented in `internal/cc`, with helpers in `internal/hostname`, `internal/ssh`, `internal/writefile`, `internal/util`.

## Requirements

### Requirement: Phase chains

The `Applier` SHALL provide four chains, each running every applier in the chain even if earlier ones fail and returning all errors joined with `errors.Join`:

- `InitApply`: modules, sysctls, hostname, write files, environment, initcmd.
- `BootApply`: data sources, modules, sysctls, hostname, DNS, wifi, password, SSH keys (no network), k3s (no restart), write files, environment, bootcmd.
- `RunApply`: modules, sysctls, hostname, DNS, wifi, password, SSH keys (with network), write files, environment, runcmd, install, k3s install.
- `InstallApply`: k3s with restart.

#### Scenario: Error aggregation

- **WHEN** one applier in a chain fails
- **THEN** the remaining appliers still run and the returned error wraps every failure

### Requirement: Injected dependencies

`Applier` SHALL perform OS effects only through injected `iface` implementations (filesystem, command runner, module loader, sysctl applier, mounter, hostname setter) and a `shadow.PasswordSetter`, with `NewDefaultApplier` wiring the `osimpl` implementations.

#### Scenario: Unit testing

- **WHEN** tests construct an `Applier` with mocks
- **THEN** no real OS state is modified

### Requirement: Modules

ApplyModules SHALL skip modules already listed in `/proc/modules` and otherwise load each configured entry, treating the first space-separated token as the module name and the rest as parameters; a load failure SHALL return an error naming the module.

#### Scenario: Parameters

- **WHEN** the entry is `nf_conntrack hashsize=1024`
- **THEN** the module `nf_conntrack` is loaded with parameters `hashsize=1024`

### Requirement: Sysctls

ApplySysctls SHALL write each key's value under `/proc/sys`, converting dots in the key to path separators.

#### Scenario: Key mapping

- **WHEN** the key is `net.ipv4.ip_forward`
- **THEN** the value is written to `/proc/sys/net/ipv4/ip_forward`

### Requirement: Hostname

ApplyHostname SHALL set the hostname from the config, falling back to the persisted `/var/lib/rancher/k3os/hostname`, do nothing if neither is available, then write `/etc/hostname` from the live hostname and rewrite the `127.0.1.1` line in `/etc/hosts`.

#### Scenario: No hostname

- **WHEN** neither config nor persisted file supplies a name
- **THEN** nothing is changed

### Requirement: Password

ApplyPassword SHALL do nothing when no password is configured, and otherwise set the password for user `rancher` via the shadow package (see user-password-management).

#### Scenario: Empty password

- **WHEN** `k3os.password` is empty
- **THEN** the password setter is not called

### Requirement: Command lists

ApplyRuncmd, ApplyBootcmd and ApplyInitcmd SHALL run each command string through a shell in order and stop at the first failure.

#### Scenario: Failure

- **WHEN** the second of three commands fails
- **THEN** the third is not run and the error is returned

### Requirement: Write files

ApplyWriteFiles SHALL, for each `write_files` entry, decode content (supported encodings via `util.DecodeContent`), create parent directories, write to a temp file in the target directory, chmod to the requested permissions (default 0644), chown via the `chown` command when an owner is given, and atomically rename into place. Per-file failures SHALL be logged and SHALL NOT abort remaining files.

#### Scenario: Bad encoding

- **WHEN** an entry's content cannot be decoded
- **THEN** the error is logged and the next entry is processed

### Requirement: SSH authorized keys

SSH key application SHALL find the `rancher` user's uid, gid and home from `/etc/passwd`, ensure `~/.ssh` (0700) exists and is owned by that user, and append each key not already present to `authorized_keys` (0600) using an atomic write. A key written as a URL (e.g. `github:user`, `gitlab:user`, or an http(s) URL) SHALL be fetched only when networking is permitted (RunApply), retrying up to 10 times one second apart, and SHALL be skipped otherwise.

#### Scenario: Boot phase URL key

- **WHEN** BootApply encounters key `github:alice`
- **THEN** nothing is fetched or written for that key

#### Scenario: Duplicate key

- **WHEN** the key is already in `authorized_keys`
- **THEN** it is not appended again

### Requirement: DNS and NTP

ApplyDNS SHALL always write `/etc/connman/main.conf` with `NetworkInterfaceBlacklist=veth`, `PreferredTechnologies=ethernet,wifi`, `FallbackNameservers` set to the configured nameservers (default `8.8.8.8`), and `FallbackTimeservers` when NTP servers are configured.

#### Scenario: Default nameserver

- **WHEN** no nameservers are configured
- **THEN** `FallbackNameservers=8.8.8.8` is written

### Requirement: Wifi

ApplyWifi SHALL do nothing without configured networks; otherwise it SHALL write `/var/lib/connman/settings` enabling WiFi without tethering and `/var/lib/connman/cloud-config.config` with one `service_wifi<N>` section per network.

#### Scenario: Two networks

- **WHEN** two networks are configured
- **THEN** sections `service_wifi0` and `service_wifi1` are written

### Requirement: Data sources

ApplyDataSource SHALL write `/etc/conf.d/cloud-config` with `command_args` set to the space-joined data sources, and do nothing when none are configured.

#### Scenario: No data sources

- **WHEN** the list is empty
- **THEN** no file is written

### Requirement: Environment

ApplyEnvironment SHALL merge the configured variables over the existing `/etc/environment` (tolerating comments, `export` prefixes and quoted values) and rewrite it as `KEY="value"` lines; it SHALL do nothing when no variables are configured.

#### Scenario: Merge

- **WHEN** `/etc/environment` has `A="1"` and config sets `B=2`
- **THEN** the file contains both

### Requirement: k3s installation

ApplyK3S SHALL do nothing in `install` mode. Otherwise it SHALL run `/usr/libexec/k3os/k3s-install.sh` with `INSTALL_K3S_NAME=service`, using `/sbin/k3s` (skip download, read-only bin dir `/sbin`) or `/usr/local/bin/k3s` (skip download) when present, `INSTALL_K3S_SKIP_START=true` when not restarting, `K3S_URL` and default args `agent` when a server URL is set (else `server` when no k3s args), `K3S_TOKEN` when set, `--node-label` for each configured label plus `k3os.io/mode` and `k3os.io/version` (sorted), and `--kubelet-arg register-with-taints=<taint>` for each taint. With no restart and no `/sbin/k3s`, or when no binary exists and the call is not an install, it SHALL do nothing.

#### Scenario: Agent

- **WHEN** `server_url` is set and no k3s args are given
- **THEN** the install script is run with `K3S_URL` set and argument `agent`

#### Scenario: Install mode

- **WHEN** the current mode is `install`
- **THEN** k3s is not installed

### Requirement: Install trigger

ApplyInstall SHALL run `k3os install` only when the current mode is `install`.

#### Scenario: Other modes

- **WHEN** the mode is `live`
- **THEN** no install command runs
