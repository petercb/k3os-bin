## REMOVED Requirements

### Requirement: Flag sources

**Reason**: The `flagsource` package has no production consumer; the cloud-config flags reader in `internal/config` covers the actual use case. (Draft assumes option A in design.md.)

**Migration**: None. No production code depends on it.
