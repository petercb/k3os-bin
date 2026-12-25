## 1. Decide

- [ ] 1.1 Check the original k3OS shell bootstrap for local-mode behaviour
- [ ] 1.2 Owner picks A or B; record in design.md

## 2. Implement (option A)

- [ ] 2.1 Update `bootstrap_test.go`: remove the "local mode skips" case, add a test that the config runner is always called
- [ ] 2.2 Remove `Bootstrapper.Mode`, the `mode` parameter and the early return in `SetupConfig`
- [ ] 2.3 Run `make test` (Docker `golang:1` on macOS), `make lint`, `make qemu-integration`

## 2'. Implement (option B)

- [ ] 2'.1 Tests first for the new ordering in `internal/boot`
- [ ] 2'.2 Move or gate `SetupConfig` after detection; replace the delta spec accordingly
- [ ] 2'.3 Add a local-mode QEMU scenario if none exists
