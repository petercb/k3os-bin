## 1. Decide

- [ ] 1.1 Owner picks option A (persist + teardown) or B (remove pool); record in design.md
- [ ] 1.2 For A, agree the shutdown-hook contract with the K3OS rootfs repo

## 2. Implement (option A)

- [ ] 2.1 Tests first: `Pool` save/load round-trip, reverse unmount from a loaded file, missing/corrupt file
- [ ] 2.2 Persist the pool at the end of `rc.Run`
- [ ] 2.3 Add the teardown subcommand (root check like other subcommands) and register it in `internal/cli/app`
- [ ] 2.4 Extend a QEMU integration scenario to assert the file exists after boot
- [ ] 2.5 Run `make test`, `make lint`, `make qemu-integration`

## 2'. Implement (option B)

- [ ] 2'.1 Remove `mount.Pool`, `ApplyTracked`, `Trackable`, `rc.MountPool` and their tests; replace `ApplyTracked` call with `Apply`
- [ ] 2'.2 Replace the delta spec with a REMOVED `Mount pool tracking` requirement
