## 1. Decide

- [ ] 1.1 Owner picks option A, B or C; record in design.md
- [ ] 1.2 For A: confirm `kmodule.Prober` semantics for names with `-`/`_`, already-loaded modules, built-ins and "not found" errors

## 2. Tests first

- [ ] 2.1 Table tests for deterministic alias resolution (several patterns matching one alias always give the same module)
- [ ] 2.2 A test with a counting fake that proves the module directory / `modules.dep` is read once regardless of how many aliases are loaded
- [ ] 2.3 A test that unresolvable aliases return a distinguishable "not found" result that `rc.modaliases` ignores

## 3. Implement

- [ ] 3.1 Build the resolver once in `rc.modaliases` and reuse it for every alias
- [ ] 3.2 Switch module loading to the new resolver; remove `pault.ag/go/modprobe` if unused (`go mod tidy`)
- [ ] 3.3 Keep logging for real load errors; keep ignoring "not found"

## 4. Verify

- [ ] 4.1 `make test` (Docker `golang:1` on macOS), `make lint`
- [ ] 4.2 Run the three `make qemu-integration*` jobs several times; `rc.hotplug.modaliases` should drop from minutes to seconds in the phase table and the jobs should no longer approach the 600s cap
- [ ] 4.3 Compare the set of modules loaded before and after in a QEMU boot (`/proc/modules`)
- [ ] 4.4 Return `QEMU_TIMEOUT` to 600 (and `no_output_timeout` to 15m) in `.circleci/config.yml` for the three QEMU jobs; the 900s stopgap was added for the slow modalias loading
