## 1. Config reader

- [ ] 1.1 Confirm `procParser.Raw()` behaviour when `/proc/cmdline` is missing; add a test if absent
- [ ] 1.2 Tests first: reader uses an injected raw-cmdline source (fake returns a string; assert nested-map output unchanged, including the missing/empty case)
- [ ] 1.3 Inject the source into `readCmdline`; remove the `cmdlineFile` constant if no longer used
- [ ] 1.4 Ensure existing `cmdline_reader_test.go` and merge-priority tests pass unchanged

## 2. Spec and verification

- [ ] 2.1 Apply the delta spec
- [ ] 2.2 Run `make test` (Docker `golang:1` on macOS), `make lint`, `make qemu-integration`
