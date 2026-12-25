## MODIFIED Requirements

### Requirement: slog everywhere

Production code in `main.go` and `internal/` SHALL log through `log/slog` with a message and key/value attributes (e.g. `slog.Error("failed to mount", "error", err)`), and SHALL NOT import the standard `log` package. The module SHALL NOT depend on `sirupsen/logrus`.

#### Scenario: Dependency check

- **WHEN** `go.mod` is inspected
- **THEN** it does not list `logrus`

#### Scenario: No stdlib log

- **WHEN** non-test Go files under `internal/` and `main.go` are inspected
- **THEN** none imports the standard `log` package
