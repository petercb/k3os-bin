## Context

`config.readCmdline` reads the file, then `parseCmdlineArgs` builds a nested
map (dot keys → nested maps, repeated keys → slices, bare tokens → "true").
This is richer than `CmdlineParser.Flag/Contains`, so the change should feed
`Raw()` into the existing parser rather than reimplement it.

## Decisions

- Inject a small `func() string` (or the `CmdlineParser`) into the config
  reader chain; default to the u-root-backed proc parser from `internal/cmdline`.
  Keep package-level construction cheap: the proc parser reads lazily on each
  call, so it is safe before `/proc` is mounted as long as it is not called
  then (config is read after bootstrap mounts `/proc`).
- Preserve the missing-file behaviour: if `/proc/cmdline` is absent the reader
  returns nil data and no error. Confirm the proc parser's `Raw()` returns an
  empty string in that case rather than failing.
- Test-mode verifier: keep direct reads (OPEN — owner may prefer uniformity;
  the cost is that a bug in `CmdlineParser` could then mask itself in the
  integration check).

## Risks

- Subtle quoting differences between the u-root tokenizer and
  `splitCmdlineTokens`. Mitigate by feeding `Raw()` to the existing
  `parseCmdlineArgs`, not the u-root tokenizer, and keep its tests.
