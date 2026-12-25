## 1. Verify

- [ ] 1.1 Run `GOOS=linux GOARCH=riscv64 CGO_ENABLED=0 go build -tags static_build -o /dev/null .` and fix any failures
- [ ] 1.2 Run `GOOS=linux GOARCH=riscv64 CGO_ENABLED=0 go vet ./...`

## 2. Release and CI

- [ ] 2.1 Add `riscv64` to `goarch` in `.goreleaser.yaml`
- [ ] 2.2 Validate with `goreleaser check` and `goreleaser build --snapshot --clean`
- [ ] 2.3 Add a build-only riscv64 cross-compile step/job to `.circleci/config.yml` (run `circleci config validate`)
- [ ] 2.4 Update README/docs where the supported architectures are listed
