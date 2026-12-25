# Unit Testing Guidelines — k3os-bin

## Overview

This document defines the testing strategy, conventions, and tooling for the `k3os-bin` project. The goal is a fast, reliable test suite that runs in CI and on developer machines (including macOS), with OS-dependent code isolated behind interfaces. Beyond unit tests there are Docker e2e tests (`make e2e`, `e2e/`) and QEMU integration tests (`make qemu-integration*`, `integration/qemu/README.md`).

---

## Testing Framework

### Primary Tools

| Tool | Purpose | Package |
|------|---------|---------|
| `testing` (stdlib) | Test runner and benchmarks | Built-in |
| `testify/assert` | Rich assertions with readable failure messages | `github.com/stretchr/testify/assert` |
| `testify/require` | Assertions that stop test execution on failure | `github.com/stretchr/testify/require` |
| `testify/mock` | Interface-based mocking (some packages) | `github.com/stretchr/testify/mock` |

### When to Use `assert` vs `require`

- Use `require` when a failure makes subsequent assertions meaningless (e.g., checking `err == nil` before using the result)
- Use `assert` when you want to collect multiple failures in a single test run

```go
func TestReadConfig(t *testing.T) {
    cfg, err := config.ReadConfig()
    require.NoError(t, err)           // Stop if this fails
    assert.Equal(t, "expected", cfg.Hostname)  // Collect multiple
    assert.NotEmpty(t, cfg.K3OS.Modules)
}
```

---

## Test Commands

### Platform notes

This project targets Linux only. Several packages (for example `internal/mount`) use Linux-specific APIs, so the full test suite must run on Linux.

On Linux hosts, run tests directly (no `GOOS` prefix required). CircleCI uses the same commands. Linux-only code has `unsupported.go` stubs so many packages also build and test on macOS.

On **macOS and Windows**, setting `GOOS=linux` cross-compiles test binaries for Linux but **does not run them** on the host (`exec format error`). Use Docker (below) or a Linux VM to execute tests locally.

### Running Tests (Linux)

```bash
# Makefile shortcuts
make test    # go test -race -covermode=atomic -failfast ./...
make lint    # golangci-lint run ./...

# Run all tests
go test ./...

# Run all tests with race detection (CI mode)
go test -race -covermode=atomic -failfast ./...

# Run tests for a specific package
go test ./internal/config/...

# Run a specific test function
go test -run TestReadConfig ./internal/config/...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Running Tests in Docker (macOS / Windows)

Use the Go image version that matches `go` in `go.mod` (see `go.mod`; CI uses `cimg/go:1.27`). Mount the repository at `/app` and run tests inside the container:

```bash
# From the repository root on the host
docker run --rm -v "$(pwd)":/app -w /app golang:1.27-bookworm \
  go test -race -covermode=atomic -failfast ./...
```

Package-scoped runs:

```bash
docker run --rm -v "$(pwd)":/app -w /app golang:1.27-bookworm \
  go test -v ./internal/config/...

docker run --rm -v "$(pwd)":/app -w /app golang:1.27-bookworm \
  go test -v ./internal/version/...
```

Build verification (matches CI):

```bash
docker run --rm -v "$(pwd)":/app -w /app golang:1.27-bookworm \
  sh -c 'CGO_ENABLED=0 go build -o /dev/null .'
```

On macOS, `$(pwd)` resolves correctly for Docker Desktop volume mounts. On Windows, use the path format required by your Docker setup (for example `%cd%` in PowerShell with appropriate path conversion).

Packages without Linux-only dependencies (for example `internal/version`) can be tested on the host without Docker, but prefer Docker for parity with CI before pushing.

### Linting

On Linux, or inside the same Docker image:

```bash
# Run linter with auto-fix
golangci-lint run --fix --new-from-rev=HEAD ./...   # fix is also on by default in .golangci.yaml

# Run linter without auto-fix (CI mode)
golangci-lint run ./...
```

Example via Docker on macOS / Windows:

```bash
docker run --rm -v "$(pwd)":/app -w /app golangci/golangci-lint:latest-alpine golangci-lint run --fix --new-from-rev=HEAD
```

---

## Test File Conventions

### Location

All test files live alongside the code they test, following Go conventions:

```text
internal/config/
├── read.go
├── read_test.go      # Tests for config reading
├── write.go
├── write_test.go     # Tests for config writing
├── merge_test.go
└── decode.go / decode_test.go
```

### Naming

| Convention | Example |
|-----------|---------|
| Test file | `*_test.go` (same package) |
| Test function | `Test<Function>` or `Test<Function>_<scenario>` |
| Table-driven sub-test | `t.Run("<scenario>", ...)` |
| Test helper | `testHelper<Name>(t *testing.T, ...)` with `t.Helper()` |
| Mock/fake type | `Mock<Interface>` (testify) or a hand-written fake in `mock_test.go` / `*_mock_test.go` |
| Fixture file | `testdata/<name>.yaml` |

### Example Test Structure

```go
package config

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestReadConfig_MergesMultipleSources(t *testing.T) {
    // Arrange
    // ...setup test fixtures...

    // Act
    cfg, err := ReadConfig()

    // Assert
    require.NoError(t, err)
    assert.Equal(t, "expected-hostname", cfg.Hostname)
}
```

---

## Table-Driven Tests

Use table-driven tests for functions with multiple input/output scenarios:

```go
func TestCamelToSnake(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {
            name:     "camelCase to yaml-key",
            input:    "sshAuthorizedKeys",
            expected: "ssh_authorized_keys",
        },
        {
            name:     "already lowercase",
            input:    "hostname",
            expected: "hostname",
        },
        // Add edge cases here
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            result := camelToSnake(tc.input)
            assert.Equal(t, tc.expected, result)
        })
    }
}
```

---

## Mocking Strategy

### When to Mock

Many packages in this project interact directly with the OS (mount syscalls, file I/O, `/proc` reads, `modprobe`). To test these packages without requiring root or a Linux environment:

1. **Define interfaces** for OS-dependent operations
2. **Create mock implementations** using `testify/mock`
3. **Inject dependencies** via function parameters or struct fields

### Interface Pattern

OS-dependent operations are defined as small interfaces in `internal/iface` (`FileSystem`, `CommandRunner`, `Mounter`, `ModuleLoader`, `SysctlApplier`, `HostnameSetter`, `BlockProber`, `LoopAttacher`, `PartitionGrower`, `ClockSyncer`, `CmdlineParser`, ...). Production implementations live in `internal/iface/osimpl`. Consumers (for example `cc.Applier`) hold interface fields, so tests inject fakes.

```go
// internal/iface/iface.go
type Mounter interface {
    Mount(device, target, mType, options string) error
    ForceMount(device, target, mType, options string) error
    Mounted(target string) (bool, error)
}
```

### Mock Pattern

```go
// internal/cc/*_mock_test.go
package cc

import "github.com/stretchr/testify/mock"

type MockMounter struct {
    mock.Mock
}

func (m *MockMounter) Mount(device, target, mType, options string) error {
    args := m.Called(device, target, mType, options)
    return args.Error(0)
}

func (m *MockMounter) Mounted(target string) (bool, error) {
    args := m.Called(target)
    return args.Bool(0), args.Error(1)
}
```

### Using Mocks in Tests

```go
func TestUpgradeComponent_MountsBeforeCopy(t *testing.T) {
    mockMounter := new(MockMounter)
    mockMounter.On("Mount", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
        Return(nil)

    // ... use mockMounter in the code under test ...

    mockMounter.AssertExpectations(t)
}
```

---

## Test Categories

### Pure Logic Tests

No OS dependencies; test directly: `config` (decode, merge, write, helpers), `system` path helpers, `version`, `mode` (with temp files), `cmdline`, `flagsource`, `diskutil` partition-table logic, `mount` pool and device resolution.

### I/O-Dependent Tests (use fakes)

| Package | Strategy |
|---------|----------|
| `config` readers | `testdata/` fixtures and `t.TempDir()` |
| `cc` appliers | Inject fakes for `FileSystem`, `CommandRunner`, `ModuleLoader`, `SysctlApplier`, `Mounter`, `HostnameSetter`, `PasswordSetter` |
| `boot/bootstrap`, `boot/modes`, `boot/finalize` | Fakes from `mock_test.go` in each package |
| `hostname`, `ssh`, `writefile`, `shadow` | Temp directories and fake filesystems |
| `iface/osimpl`, `devpopulate`, `loopdev` | Temp directories; Linux-specific paths guarded by build tags |

### System-Level Tests (Linux + root)

Code that performs real mounts, pivot_root, loop devices or boots a kernel is covered by the Docker e2e tests and the QEMU integration tests rather than unit tests: `enterchroot`, `transferroot`, `namespace` mounts, `boot/` end to end. Use `boot/testmode` for JSON-reporting runs under QEMU.

Use build tags for Linux-only tests:

```go
//go:build linux

package mount
```

---

## Test Data / Fixtures

Store test fixtures in `testdata/` directories within each package:

```text
internal/<pkg>/
├── testdata/
│   └── <fixture>.yaml
├── <file>.go
└── <file>_test.go
```

Go's `go test` automatically excludes `testdata/` from compilation.

---

## Coverage

Coverage is collected with `-covermode=atomic` in CI. There is no enforced numeric threshold; aim to cover pure-logic packages thoroughly and new code with tests. System-level packages rely on e2e and QEMU coverage.

### Coverage Commands

Run on Linux or inside the Docker image from [Running Tests in Docker](#running-tests-in-docker-macos--windows):

```bash
# Generate coverage profile
go test -coverprofile=coverage.out ./internal/...

# View coverage summary
go tool cover -func=coverage.out

# Generate HTML report
go tool cover -html=coverage.out -o coverage.html
```

---

## CI Integration

CircleCI (`.circleci/config.yml`) runs on every push:

1. Unit tests: `go test -race -covermode=atomic -failfast ./...`
2. Build and smoke run
3. Docker e2e tests (`make e2e`)
4. QEMU integration jobs (live, GPT disk, MBR disk)
5. Linter (`make lint`) must pass with zero issues

---

## Test Anti-Patterns to Avoid

| Anti-Pattern | Instead Do |
|-------------|-----------|
| Testing private functions directly | Test via public API |
| Relying on global state | Use dependency injection |
| Hard-coding file paths | Use `t.TempDir()` or `testdata/` |
| Ignoring errors in tests | Always check errors with `require.NoError` |
| Large monolithic test functions | Break into focused sub-tests with `t.Run` |
| Testing the framework (yaml parsing) | Test your logic, not third-party libraries |
| Sleep-based synchronization | Use channels, waitgroups, or polling |
| Happy-path only tests | Include error cases, edge cases, empty inputs |

---

## Edge Cases to Always Consider

For every function under test, consider:

1. **Empty/nil inputs**: Empty slices, nil maps, zero values
2. **Missing files**: Config files that don't exist
3. **Permission errors**: Operations that require root
4. **Invalid data**: Malformed YAML, unexpected types
5. **Boundary conditions**: Empty `config.d/` directory, single vs. multiple sources
6. **Concurrency**: If the code could be called concurrently
7. **Platform differences**: Tests that would fail on macOS vs Linux
