## 1. Decide

- [ ] 1.1 Confirm option A (delete) or B (wire in) with the owner; record it in design.md
- [ ] 1.2 `grep -rn internal/flagsource` to re-confirm there are still no importers

## 2. Implement (option A)

- [ ] 2.1 Remove `internal/flagsource/`
- [ ] 2.2 Run `go mod tidy` and check whether any dependency became unused
- [ ] 2.3 Apply the delta spec (requirement removed) and update docs/technical.md and docs/architecture.mermaid if they mention it
- [ ] 2.4 Run `make test` (Docker `golang:1` on macOS) and `make lint`

## 2'. Implement (option B)

- [ ] 2'.1 Write the consumer's tests first, then wire `flagsource.Merge` into it
- [ ] 2'.2 Replace the delta spec with a MODIFIED `Flag sources` requirement describing the consumer
