## MODIFIED Requirements

### Requirement: Consumers use the interface

Mode detection, init debug detection, finalizer TTY discovery, enterchroot debug detection, test-mode activation in `main` and the cloud-config command line reader in `internal/config` SHALL obtain command line data through `iface.CmdlineParser` (or equivalent u-root-backed parsing) rather than ad hoc reads of `/proc/cmdline`. The config reader MAY apply its own dot-notation expansion on top of `CmdlineParser.Raw()`. The only exception is the test-mode verifier, which reads `/proc/cmdline` itself so that its checks are independent of the code under test.

#### Scenario: Mocking

- **WHEN** a test supplies a mock `CmdlineParser`
- **THEN** mode detection uses its values

#### Scenario: Config reader uses injected source

- **WHEN** a test supplies a raw command line `k3os.server_url=https://x k3os.labels=a k3os.labels=b`
- **THEN** the cloud-config command line reader yields `k3os.server_url` and a two-element `k3os.labels` slice without touching `/proc/cmdline`
