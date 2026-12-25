## Context

The `k3os` binary is built statically with `-ldflags "-s -w"`. `whydeadcode`
is a tool that inspects a linked Go binary and reports why the linker could
not deadcode-eliminate methods (reflect `Method`/`MethodByName` use, etc.).
It is invoked on a built binary, so it is an analysis step, not a library
dependency.

## Goals / Non-Goals

**Goals:** get a baseline report; remove avoidable findings in this module;
leave a repeatable command.

**Non-Goals:** forking or replacing large dependencies solely to satisfy the
tool; a hard CI gate unless the output is clean and stable.

## Decisions

- Install as a developer tool (`go run github.com/aarzilli/whydeadcode@<pinned>`
  or a `tool` directive in `go.mod`), not a runtime dependency. Pin the
  version; check how the tool is expected to be invoked in its README first.
- Analyse the production build flags (`CGO_ENABLED=0`, `-tags static_build`),
  matching `.goreleaser.yaml`.
- Report-only in CI at first; promote to a gate only if the baseline is clean.

## Risks / Trade-offs

- Most findings may originate in dependencies (`u-root`, `go-blockdevice`,
  `mapstructure`) → record and accept rather than fork.
