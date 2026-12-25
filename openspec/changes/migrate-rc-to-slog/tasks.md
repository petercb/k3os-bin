## 1. Migrate

- [ ] 1.1 `grep -rn '"log"' --include='*.go' internal main.go` to re-list stdlib `log` imports
- [ ] 1.2 Convert `internal/cli/rc/rc.go` calls to `slog` with structured attributes and deliberate levels; drop the `log` import
- [ ] 1.3 Convert `internal/enterchroot/enter.go:70`; drop the `log` import
- [ ] 1.4 Check no test or tool parses the old rc log lines (`grep -rn "cannot write to\|Loading kernel modules" integration e2e internal`)

## 2. Guard and spec

- [ ] 2.1 Add a lint rule (or AST test) forbidding stdlib `log` in non-test code
- [ ] 2.2 Apply the delta spec
- [ ] 2.3 Run `make test` (Docker `golang:1` on macOS), `make lint`, `make qemu-integration`
