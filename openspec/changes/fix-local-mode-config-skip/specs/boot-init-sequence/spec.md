## MODIFIED Requirements

### Requirement: Initrd config application in bootstrap

SetupConfig SHALL run the initrd-phase cloud-config application (`cliconfig.RunInitrd`, i.e. `InitApply`) on every boot, regardless of the boot mode, because bootstrap runs before the mode is detected. (Draft assumes option A in design.md.)

#### Scenario: Local mode skip

- **WHEN** bootstrap reaches SetupConfig, whatever mode is later detected (including `local`)
- **THEN** the config runner is called and its error, if any, is returned wrapped
