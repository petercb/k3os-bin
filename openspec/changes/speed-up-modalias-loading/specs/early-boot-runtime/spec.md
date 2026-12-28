## MODIFIED Requirements

### Requirement: Module loading by modalias

The hotplug step SHALL read every `/sys/bus/*/devices/*/modalias`, resolve each alias with glob matching against `/lib/modules/<kernel>/modules.alias`, and load the module; "module isn't in the module directory" errors SHALL be ignored. Resolution SHALL be deterministic (the same alias always selects the same module) and its cost SHALL NOT grow with the product of the number of aliases and the number of modules: the module directory and dependency data SHALL be read once per boot, not once per alias. For `usb*` entries under `/sys/devices` with a `uevent` file it SHALL write `add` to the uevent file. It SHALL then populate `/dev` (see block-device-discovery).

#### Scenario: Missing alias file

- **WHEN** `modules.alias` does not exist
- **THEN** the lookup table is empty and aliases are loaded as-is

#### Scenario: Many unmatched aliases

- **WHEN** hundreds of device aliases match no module
- **THEN** the module directory is scanned at most once and each alias is rejected without further file reads

#### Scenario: Overlapping patterns

- **WHEN** an alias matches more than one pattern in `modules.alias`
- **THEN** the same module is chosen on every boot
