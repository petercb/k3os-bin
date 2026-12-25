# user-password-management Specification

## Purpose

Defines pure-Go password setting for local users, replacing the former `chpasswd` shell-out. Implemented in `internal/shadow`.

## Requirements

### Requirement: Password setter interface

`shadow.PasswordSetter` SHALL provide `SetPassword(fs, username, password)`; `shadow.Setter` SHALL implement it and be used by the cloud-config applier for user `rancher`.

#### Scenario: Wiring

- **WHEN** `cc.NewDefaultApplier` is created
- **THEN** its `Password` field is a `shadow.Setter`

### Requirement: Hashing

A password that does not start with `$` SHALL be treated as plaintext and hashed as SHA-512 crypt (`$6$...`) using `go-crypt/crypt`; a password starting with `$` SHALL be taken to be an already-hashed value and written verbatim. An empty password SHALL be a no-op.

#### Scenario: Plaintext

- **WHEN** the password is `hunter2`
- **THEN** the stored field begins with `$6$`

#### Scenario: Pre-hashed

- **WHEN** the password is `$6$salt$hash`
- **THEN** the stored field equals the supplied string

### Requirement: Shadow file update

The setter SHALL read `/etc/shadow`, replace only the password field of the named user's line (preserving remaining fields), and return an error if the user is absent. The file SHALL be replaced atomically by writing a temp file in `/etc`, setting mode 0640, and renaming it over `/etc/shadow`, removing the temp file on any failure.

#### Scenario: Unknown user

- **WHEN** the user has no line in `/etc/shadow`
- **THEN** an error "user <name> not found" is returned and the file is unchanged

#### Scenario: Other fields preserved

- **WHEN** the user's line is `rancher:*:19000:0:99999:7:::`
- **THEN** only the second field changes
