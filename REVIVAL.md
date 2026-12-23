# Eitri revival

## Findings and direction

The first Cocom README envisioned editor-independent practice, snippet injection, profiling and a diff key. The current implementation already has deterministic linking, cancelable process groups/jobs, bounded streams, save recovery, release automation and a tested TUI. Older contributor notes about races, missing tests, fallback submissions and CI describe pre-refactor code. Baseline (56e0394, macOS arm64, Go 1.27.5): build, help/version, tests, race, vet and five packaging tests passed. The CLI entry point had no tests.

The valuable abstraction is **problem + workspace → linked program → ordered sample verdicts**. Keep Go, Bubble Tea, YAML, the existing judge and editor freedom. No rewrite, database, language plug-ins or cloud account. Make practice reproducible: keep recent problems in memory, save inputs and expectations deliberately, replay without the browser, explain failures. Save metadata and expectations, not actual output or source. Treat URLs and samples as potentially private.

Research: [Competitive Companion](https://github.com/jmerle/competitive-companion#custom-tools) sends one JSON problem at a time, including contest batches. [oj](https://github.com/online-judge-tools/oj) and [cf-tool](https://github.com/xalanq/cf-tool) demonstrate durable local samples; [CPH](https://github.com/agrawal-d/cph) brings custom tests into VS Code. Reuse Companion JSON instead of inventing a project format. [Bubble Tea commands](https://github.com/charmbracelet/bubbletea/blob/v2.0.0/tutorials/commands/README.md) complete asynchronously: retain generation checks and keep disk work outside Update.

## Shipped in the working tree

- One bounded Companion reader and problem conversion for live intake and local replay. `s` creates a new private `.eitri/` snapshot including added cases. `--problem FILE` opens it offline; `--check [--json]` judges existing source without starting the server or editor. See the [runnable example](README.md#try-it-without-a-browser).
- `[` / `]` cycle through the last 20 deliveries, including duplicates. Only one problem is active; switching cancels work, preserves inputs and discards verdicts. `d` selects the next failure and shows the first mismatch after the same trimming as the judge. Saves clear obsolete case dots and output. Interactive and empty checks never report success.
- Solution reads/creation use Go’s [os.Root](https://go.dev/blog/osroot); terminal text is stripped of control effects. Case indicators scale with terminal width. Runs stop above 32 MiB combined sample output; unchecked cases stay NA. No new dependencies. This is **not** a sandbox: use trusted code, configs, local clients and editors.
- Migration: route solution files inside `--root` (adjust relative paths; avoid absolute or escaping symlinks). This restriction does not apply to configured template/library inputs. Supply both input and output as strings, even when empty. Snapshots are limited to 4 MiB; explicit saves avoid surprise writes. No package was published. Release guidance now matches the separate Homebrew tap.

## Review and measurements

Three repetitions of `go test -run '^$' -bench . -benchmem -count=3 ./core` on an Apple M4, Go 1.27.5. Median values, same 100-snippet chain, no persistent cache: parse `lib.regex` once per link instead of once per file. Filesystem cost still dominates; these are not compiler timings.

| Benchmark | Time before → after | Allocations/op | Bytes/op |
| --- | --- | --- | --- |
| LinkFiles | 586 → 404 µs | 7,025 → 3,172 | 819,719 → 316,558 |
| SolutionWorkspace | 1.898 → 1.767 ms | 8,500 → 4,661 | 1,010,590 → 511,307 |

Go 1.25.11 clean build cache, tests and vet passed. Go 1.27.5 tests, race, vet, module verification, local install and Linux/Windows amd64 cross-builds passed. Main-package coverage went from 0 to 39.5%; CLI subprocess tests cover real exits, reporting and no source creation. Five packaging tests and the website suite passed (13 Node tests, 24 configuration checks, three transformations, four starter programs; OCaml 5.5.0 built temporarily from local cache).

The old macOS smoke failed on **both** binaries: file creation wasn't a watcher-ready signal and an undrained PTY could stall the UI. The test now drains until registration, verifies save-triggered AC, exports, checks offline with the live port occupied, and quits normally. Repeated passes plus separate first-run picker and offline WA/diff checks. Not verified: native Windows/Linux sessions, browser clicks, real clipboard/submission, or a GoReleaser publication.

## Next, in priority order

| Area | Investment and trade-off | Success criterion |
| --- | --- | --- |
| P0 Essential repairs | Bound cumulative `/tests` intake and review local-client trust. Medium; avoid rejecting real Companion clients. | Repeated posts stay within a budget and return clear backpressure. |
| P1 Developer experience | Run PTY smoke in macOS CI; add native Windows process-job checks. Medium; OS maintenance. | Detect missed saves and leaked descendants on target systems. |
| P1 User experience | Offer a minimal runnable first-run starter, keeping advanced templates opt-in. Medium; maintain OS/toolchain variants. | First AC without hand-creating library directories. |
| P1 Architecture | Track the exact snippet dependencies of the active solution. Medium; avoid long-lived mutable caches. | Editing a used snippet invalidates a pending submission; unrelated edits do not. |
| P2 Modernization | Test minimum and current Go versions in CI. Low effort, extra runner time. | Flag compatibility failures before release. |
| P2 Performance | Profile sparse libraries at 1,000+ files before adding indexing. Medium; cache invalidation is costly. | Lower end-to-end save latency with identical linked output. |
| P2 Capability | Optional token/float checkers with explicit tolerances. Medium; retain strict default. | Both modes agree on adversarial whitespace, NaN and rounding fixtures. |
| P3 Experiment | Seeded differential testing against a trusted reference solver. High cost; cap time and output. | Save a minimized failing case replayable by the ordinary checker. |
