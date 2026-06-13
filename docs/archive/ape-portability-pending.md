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
  `FinishGeneratingDosHeader` for the DOS words and deterministic heredoc
  terminator. It no longer emits a synthetic PE header; Windows is only kept in
  the effective support vector when an amd64 payload defines a valid `ape_pe`
  image.
- The shell script is split into explicit generation helpers and now follows a
  more Cosmopolitan-like order: `command -v "$0"`, optional system `ape`,
  cached extracted loader, `uname -m`, `uname -s`, Unix/XNU/BSD dispatch, and
  explicit `--assimilate` guards.
- Support vectors now control which Unix/XNU dispatch blocks are emitted in the
  shell prologue instead of leaving disabled platform families reachable.
- Darwin loader cache paths are architecture, hash, and prologue-version scoped,
  and the prologue creates the cache parent directory before extraction.
- Discovery `printf` ELF headers and assimilation `printf ... >&7` headers are
  emitted separately and covered for fat binaries.
- `APEDBG='`, custom shell prologue injection, and `go tool cosmoape`
  `inspect`/`dump-prologue` are implemented for APE debugging workflows.
- Assimilation `printf` paths now reuse per-architecture shell variables so the
  parser-visible literal `printf '...'` headers remain one-per-payload.
- The shell path fallback and machine dispatch are closer to `apelink.c`, using
  one resolved `$m`/`$k` pair and a versioned `.ape-gosmo1` loader cache base
  with arch/hash suffixes.
- `GOOS=cosmo GOARCH=arm64` builds again after teaching the linker to keep
  Cosmo/ELF arm64 section-relative and TLS IE relocations internal to the ELF
  relocation stream. The Apple Silicon loader also accepts PIE-style
  `PT_INTERP`/`PT_DYNAMIC`, maps `ET_DYN` payloads relative to `virtmin`, applies
  `R_AARCH64_RELATIVE` entries from `PT_DYNAMIC`, and runs `hello.com` via both
  `sh` and `zsh`.
- The prologue generator now has documented region constants, a `shellBuilder`,
  testable placeholder patching and header padding helpers, uniform `|| exit`
  spelling, broader architecture aliases, and tests for Unix-only/MZ/jartsr
  invariants, heredoc escaping, and accidental terminators.
- The synthetic Mach-O patch area is allocated after the generated shell script
  while preserving the first 4 KiB text-only Unix safety region, avoiding hidden
  overlap between a growing prologue and binary header bytes.
- The embedded Darwin amd64 Mach-O morph header now follows `GenerateMacho`
  shape more closely: `__PAGEZERO`, PT_LOAD-derived `__APE*` segments,
  deterministic `LC_UUID`, and `LC_UNIXTHREAD` selecting `_apple`, `_start`,
  or the ELF entry fallback.
- Darwin amd64 `--assimilate` has been validated on Big Sur using a copy of
  `hello.com`; it morphs the file into a native Mach-O x86_64 executable that
  runs directly.
- The PE path now validates a real `ape_pe` image, patches DOS `e_lfanew` to
  the linked PE header, applies Cosmopolitan-style RVA/raw-offset skew for
  headers, sections, and import tables, and rejects explicit `kPe` output when
  `ape_pe` is missing instead of fabricating Windows compatibility.
- Final payload layout now follows the core of Cosmopolitan's `ThirdPass`:
  payloads are copied from the `PT_LOAD` file image range (`minload..maxload`),
  placed with ELF page congruence, skewed through offset relocations, aligned
  to 64 KiB when a real PE image is present, and reflected consistently in
  printf ELF headers, PE `e_lfanew`/RVA fixups, and embedded Darwin amd64
  Mach-O segment file offsets.
- ZIP assets carried by input ELFs are now modeled explicitly instead of being
  preserved by accidental tail copying. The builder detects `.zip`, validates
  the final EOCD, rejects ZIP64/split archives, deduplicates identical
  cross-architecture assets, drops the generic `.symtab`, copies local file
  records after the final payload image, rewrites central-directory local file
  offsets, and emits a fresh EOCD at the final APE EOF.
- `go tool cosmoape combine` can now build a portable APE from multiple
  architecture inputs. It accepts both raw linker ELFs and single-architecture
  `.com` APE files, extracts and normalizes payload ELF offsets from existing
  APEs, embeds default Darwin loaders from `GOROOT/pkg/tool`, and exposes
  payload architecture information through `inspect`.
- `go build` now treats `GOOS=cosmo GOARCH=amd64,arm64` as a first-class
  multiarch orchestration mode. The comma-separated value is intercepted before
  package loading, rebuilt as real per-architecture `cosmo/amd64` and
  `cosmo/arm64` outputs, and combined with the shared `cmd/internal/cosmoape`
  builder so the compiler, linker, build tags, cache, and `runtime.GOARCH`
  never see a synthetic architecture.
- `make.bash` now installs the required Darwin loaders deterministically after
  bootstrap. It always provisions both `pkg/tool/darwin_arm64/ape-m1.gz` and
  `pkg/tool/darwin_amd64/ape-x86_64.gz`, builds them with `gzip -n` when a
  usable Darwin compiler is available, and otherwise falls back to the
  committed `ape/*.gz` loader blobs without rewriting those fallback inputs.

## APE Prologue Gaps

- The DOS/MZ prefix is closer to Cosmopolitan, but still uses fixed script
  reservation regions. Its `e_lfanew` is now real when `ape_pe` exists, but the
  surrounding prologue still needs to become pass/layout driven.
- The shell script is still not byte-for-byte equivalent to Cosmopolitan and
  still lacks several loader/kernel combinations handled by `apelink.c`.
- Classic ELF assimilation via `exec 7<> "$o"` and `printf ... >&7` is now
  emitted, but still needs native Linux/BSD validation before it can be called
  complete.
- The script still relies on fixed entry regions (`0x400` and `0x80`) for
  safety. A pass-based prologue size and relocation model should replace those
  constants.
- Parser tests cover modern printf headers and `dd` spans, including historical
  quoting/order forms accepted by Cosmopolitan `assimilate.c`, but should keep
  expanding as more legacy forms are imported.

## Strategy And Format Gaps

- `kPe` is backed by the real `ape_pe` fixup path and intentionally fails when
  the input does not provide `ape_pe`. `kMacho` is selected explicitly but still
  fails until standalone native Mach-O output exists.
- The Go linker does not yet emit an `ape_pe` payload for ordinary
  `GOOS=cosmo` binaries, so default single-arch outputs currently omit Windows
  from their effective support vector rather than claiming fake compatibility.
- Native `kMacho` output is still not enabled as a standalone strategy; current
  work covers the embedded Darwin amd64 morph header used by APE assimilation.
- `ThirdPass`-style load-image copying, ELF congruence, PE 64 KiB skew
  alignment, Mach-O file-offset skewing, payload offset relocations, and ZIP
  asset copying are implemented in `cmd/internal/cosmoape`. Remaining work in
  this area is mostly platform validation and any future non-ZIP/non-load asset
  classes that intentionally live outside `PT_LOAD`.

## Assets And Tooling Gaps

- ZIP assets already present in input ELFs are preserved through final layout,
  including central-directory offset rewriting. The generic `.symtab` ZIP entry
  is intentionally dropped like Cosmopolitan `apelink.c`.
- Cosmopolitan can synthesize compressed architecture-specific
  `.symtab.<arch>` ZIP entries when `__zipos_get` is linked. Gosmopolitan does
  not generate those entries yet; implementing that requires matching
  Cosmopolitan's internal `SymbolTable` serialization rather than inventing a
  lookalike format.
- `go tool cosmoape` does not yet expose a complete standalone
  `--assimilate` mode.
- Fat real-world `amd64+arm64` outputs can now be produced directly via
  `GOOS=cosmo GOARCH=amd64,arm64 go build`; broader application validation on
  Apple Silicon and Darwin Intel still needs to continue.
- Darwin arm64 `--assimilate` is emitted when an arm64 loader is embedded, but
  is not complete yet: native validation currently produces a Mach-O arm64
  loader image that exits with the loader usage text instead of the app payload.
- Linux, BSD, and Windows validation remains future work. Windows can start
  with static PE parser validation until a native host is available.

## Known Platform Notes

- Big Sur `zsh -c '~/hello.com'` rejects valid PE-style early NUL bytes with
  `exec format error`. This is a shell fallback limitation, not something to
  paper over by corrupting PE bytes.
- Rosetta must not be used for testing. Darwin Intel validation should continue
  through the remote host.
