## 1. Baseline

- [ ] 1.1 Read the whydeadcode README and choose a pinned install method
- [ ] 1.2 Build with production flags and run whydeadcode; save the baseline report in the change folder or PR description
- [ ] 1.3 Triage findings: this module vs. third-party

## 2. Remediate

- [ ] 2.1 Fix findings that originate in this module
- [ ] 2.2 Decide per third-party finding (replace / accept / upstream issue) and record the decision in design.md
- [ ] 2.3 Run `make test`, `make lint`, `make e2e`; confirm behaviour unchanged and compare binary size

## 3. Repeatability

- [ ] 3.1 Add a `make whydeadcode` target (or document the command in AGENTS.md)
- [ ] 3.2 Optionally add a report-only CI step; gate only if baseline is clean
