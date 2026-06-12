# APE Portability Pending Work

This note records the current APE portability gaps so future work does not lose
the boundary between completed infrastructure and remaining compatibility work.

## Completed Milestones

- `hello.com` for `GOOS=cosmo GOARCH=amd64` runs on Darwin Intel via explicit
  loader, `sh`, `zsh file`, and `sh -c`, with clean stdout.
- The Darwin amd64 runtime no longer leaks internal pipe wakeup bytes to stdout.
- `cmd/internal/cosmoape` is now a reusable builder used by the linker and
  `go tool cosmoape`.
- Fat APE extraction uses exact `dd skip/count` ranges instead of tail-to-EOF.
- APE support vectors and explicit strategies exist. `auto` preserves portable
  APE output, `apelink` selects like Cosmopolitan, and `elf` works for single
  Unix-only input.
- The APE prologue now uses deterministic `justine......` heredoc names and an
  assimilate-compatible `#'"` marker followed by a blank line.
- The Windows/MZ path now has a Go equivalent of Cosmopolitan's
  `FinishGeneratingDosHeader` for the DOS words, deterministic heredoc
  terminator, and `e_lfanew` pointing at the current PE header.

## APE Prologue Gaps

- The DOS/MZ prefix is closer to Cosmopolitan, but still uses a fixed
  `e_lfanew=0x80`, fixed script reservation, and the current synthetic PE
  header. It still needs to become pass/layout driven.
- The shell script is still Gosmopolitan-specific in structure. It should move
  closer to Cosmopolitan's ordering: command lookup, optional system `ape`,
  machine detection, guarded `--assimilate`, and precise loader extraction.
- Classic ELF assimilation via `exec 7<> "$o"` and `printf ... >&7` is not the
  primary path yet. Current ELF headers are emitted for parser/loader discovery
  rather than self-modifying assimilation.
- The script still relies on fixed regions (`0x400` and `0x80`) for safety. A
  pass-based prologue size and relocation model should replace those constants.
- Parser tests cover modern printf headers and `dd` spans, but should expand to
  historical argument formats accepted by Cosmopolitan `assimilate.c`.

## Strategy And Format Gaps

- `kPe` and `kMacho` are selected explicitly but intentionally fail until real
  generators exist. This is not compatibility yet.
- The current PE header is synthetic and should be replaced by real PE fixup:
  section table, RVAs, imports, `e_lfanew`, image alignment, and support-vector
  behavior.
- The current Mach-O header is simplified and should be replaced by parity with
  `GenerateMacho`: PT_LOAD-derived segments, `__PAGEZERO`, deterministic
  `LC_UUID`, and correct `LC_UNIXTHREAD`.
- Full `ThirdPass` behavior is still pending: minload/maxload planning, ELF
  congruence, PE 64 KiB image-base constraints, Mach-O restrictions, and offset
  relocations.

## Assets And Tooling Gaps

- ZIP and `.symtab` assets are not yet preserved through final layout.
- `go tool cosmoape` does not yet expose a complete `--assimilate` mode.
- Fat real-world `amd64+arm64` outputs still need validation on Apple Silicon
  and Darwin Intel.
- Linux, BSD, and Windows validation remains future work. Windows can start
  with static PE parser validation until a native host is available.

## Known Platform Notes

- Big Sur `zsh -c '~/hello.com'` rejects valid PE-style early NUL bytes with
  `exec format error`. This is a shell fallback limitation, not something to
  paper over by corrupting PE bytes.
- Rosetta must not be used for testing. Darwin Intel validation should continue
  through the remote host.
