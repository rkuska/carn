# Performance Baseline

Refreshed on December 1, 2026.

This file now reflects a full-suite rerun on Apple M4 Pro, darwin/arm64,
with Go 1.27.4 on macOS 27.0, captured ahead of the v0.5.0 tag.

## Workflow

- Run benchmark commands one at a time. Do not launch multiple
  `go test -bench` invocations in parallel, and avoid collecting numbers while
  other heavy local workloads are running.
- The suite below is grouped for readability, but investigation should narrow
  `-bench` to the specific benchmark being studied whenever possible.
- Start every performance refactor with measurement and profiling: benchmark
  the target path, capture a CPU profile with `-cpuprofile`, and inspect it
  with `go tool pprof` before changing code.
- Use [goperf.dev](https://goperf.dev/) as a Go performance reference when
  choosing optimization techniques, but only after the profile identifies the
  hot path in this codebase.

Current benchmark commands:

```bash
go test -run '^$' -bench 'Benchmark(CanonicalStoreScanSessions|CanonicalStoreParseConversationWithSubagents)$' -benchmem ./internal/source/claude
go test -run '^$' -bench 'Benchmark(ScanRollouts|LoadConversation)$' -benchmem ./internal/source/codex
go test -run '^$' -bench 'Benchmark(CanonicalStoreListCold|CanonicalStoreListWarm|CanonicalStoreSearchChunkCountQuery|CanonicalStoreDeepSearch|CanonicalStoreLoadTranscript|CanonicalStoreFullRebuild|CanonicalStoreIncrementalRebuild|CanonicalStoreParseConversations)$' -benchmem ./internal/canonical
go test -run '^$' -bench 'Benchmark(CollectFilesToSync|StreamImportAnalysis)$' -benchmem ./internal/archive
go test -run '^$' -bench 'Benchmark(ComputeOverview|ComputeActivity|ComputeTokenGrowth|ComputeStreaks|ToolAggregation|ComputeCache|ComputePerformance|ComputePerformanceWithSequence|CollectPerformanceSequenceSessions)$' -benchmem ./internal/stats
go test -run '^$' -bench 'Benchmark(BrowserLoadSessionsCold|BrowserLoadSessionsWarm|BrowserOpenConversationWarm|BrowserDeepSearchWarm|ViewerRenderContent|ViewerSearch|ViewerRenderContentLedger|ViewerDockView)$' -benchmem ./internal/app/browser
go test -run '^$' -bench 'Benchmark(ContextSeries)$' -benchmem ./internal/conversation
go test -run '^$' -bench 'Benchmark(RenderContextDock)$' -benchmem ./internal/app/elements
go test -run '^$' -bench 'Benchmark(StatsOverviewRender|StatsHeatmapRender|StatsHistogramRender|StatsCacheRender|StatsPerformanceRender)$' -benchmem ./internal/app/stats
```

## Delta Summary

Compared to the previous April 19 refresh. Allocations held steady almost
everywhere, but ns/op moved by more than 5% on over half of the suite. Most
of that is environment drift, not code: the v0.4.0 source was re-measured
on December 1 on the same machine and toolchain, and it reproduces the new
figures for the archive, source scan, canonical list and parse, stats
compute and browser list load benchmarks. Stats aggregation got faster and
the file-walking paths got slower without a code change behind either.

Movers caused by the code:

- `BenchmarkBrowserOpenConversationWarm`: `48,023` -> `64,432` ns/op
  (`+34.2%`), `536` -> `112,001` B/op, `8` -> `22` allocs/op. Opening a
  transcript now builds the Context Series and the dock's step data once.
  v0.4.0 measured on December 1 is `31,436` ns/op, `397` B/op and `7`
  allocs/op, so the change costs about 33 microseconds per open.
- `BenchmarkViewerRenderContent`: `1,854` -> `1,555` ns/op (`-16.1%`),
  `0` -> `0` B/op, `0` -> `0` allocs/op. v0.4.0 measured on December 1 is
  `1,463` ns/op, so the cached render is about 6% slower than v0.4.0 on
  the same toolchain and the drop against April is drift.

Movers reproduced by the v0.4.0 source on December 1 (environment drift):

- `BenchmarkCollectFilesToSync`: `4,386,111` -> `5,488,254` ns/op
  (`+25.1%`), `601,668` -> `603,879` B/op (`+0.4%`),
  `4,451` -> `4,452` allocs/op (`+0.0%`).
- `BenchmarkStreamImportAnalysis`: `4,146,486` -> `5,201,632` ns/op
  (`+25.4%`), `570,295` -> `572,437` B/op (`+0.4%`),
  `4,214` -> `4,214` allocs/op (`+0.0%`).
- `BenchmarkCanonicalStoreScanSessions`: `7,041,232` -> `8,232,660` ns/op
  (`+16.9%`), `3,424,631` -> `3,399,904` B/op (`-0.7%`),
  `29,974` -> `29,991` allocs/op (`+0.1%`).
- `BenchmarkCanonicalStoreParseConversationWithSubagents`:
  `1,918,770` -> `2,124,857` ns/op (`+10.7%`),
  `1,104,336` -> `1,104,916` B/op (`+0.1%`),
  `16,823` -> `16,823` allocs/op (`+0.0%`).
- `BenchmarkScanRollouts`: `6,488,075` -> `7,446,045` ns/op (`+14.8%`),
  `6,933,646` -> `7,001,380` B/op (`+1.0%`),
  `88,003` -> `88,021` allocs/op (`+0.0%`).
- `BenchmarkCanonicalStoreParseConversations`: `5,691,901` -> `6,180,434`
  ns/op (`+8.6%`), `7,387,040` -> `7,396,912` B/op (`+0.1%`),
  `100,592` -> `100,585` allocs/op (`-0.0%`).
- `BenchmarkCanonicalStoreListCold`: `1,782,627` -> `1,537,318` ns/op
  (`-13.8%`), `1,290,494` -> `1,178,759` B/op (`-8.7%`),
  `25,484` -> `23,326` allocs/op (`-8.5%`).
- `BenchmarkBrowserLoadSessionsWarm`: `35,056` -> `28,157` ns/op
  (`-19.7%`), `4,977` -> `4,977` B/op (`+0.0%`),
  `85` -> `85` allocs/op (`+0.0%`).
- `BenchmarkComputeOverview`: `-15.7%`, `-15.5%` and `-16.0%` ns/op at
  100, 1000 and 10000 sessions (`116,927` -> `98,839` at 1000), with
  B/op and allocs/op unchanged.
- `BenchmarkComputeActivity/1000`: `140,873` -> `117,163` ns/op
  (`-16.8%`), B/op and allocs/op unchanged.
- `BenchmarkComputeTokenGrowth`: `-33.8%` and `-35.0%` ns/op at 100 and
  1000 sessions (`595,815` -> `387,520` at 1000), with B/op and allocs/op
  unchanged.
- `BenchmarkComputeCache`: `-17.7%`, `-19.6%` and `-19.8%` ns/op at 100,
  1000 and 10000 sessions (`95,382` -> `76,689` at 1000), with B/op and
  allocs/op unchanged.

Movers not re-measured on v0.4.0:

- `BenchmarkBrowserLoadSessionsCold`: `1,430,022` -> `1,354,212` ns/op
  (`-5.3%`), `1,296,149` -> `1,183,645` B/op (`-8.7%`),
  `25,565` -> `23,409` allocs/op (`-8.4%`). It sits on top of
  `BenchmarkCanonicalStoreListCold` and moved with it.
- `BenchmarkCanonicalStoreLoadTranscript`: `226,249` -> `206,548` ns/op
  (`-8.7%`), `668,120` -> `668,136` B/op (`+0.0%`),
  `636` -> `636` allocs/op (`+0.0%`).
- `BenchmarkComputeStreaks/1000`: `9,576` -> `9,058` ns/op (`-5.4%`),
  B/op and allocs/op unchanged.
- `BenchmarkToolAggregation/1000`: `95,185` -> `88,054` ns/op (`-7.5%`),
  B/op and allocs/op unchanged.
- `BenchmarkComputePerformance`: `-5.9%` and `-5.4%` ns/op at 100 and
  1000 sessions (`552,064` -> `522,156` at 1000), allocs/op unchanged.
- `BenchmarkCollectPerformanceSequenceSessions`: `-11.2%` and `-8.1%`
  ns/op at 100 and 1000 sessions (`315,010` -> `289,485` at 1000),
  allocs/op unchanged.

The five `internal/app/stats` render rows and the Context Growth rows have
no comparable earlier figure: their previous numbers came from a different
machine (see Notes).

Results (Apple M4 Pro, darwin/arm64):

| Category | Package | Benchmark | ns/op | B/op | allocs/op |
| --- | --- | --- | ---: | ---: | ---: |
| `User-Facing` | `internal/app/browser` | BenchmarkBrowserLoadSessionsCold | 1,354,212 | 1,183,645 | 23,409 |
| `User-Facing` | `internal/app/browser` | BenchmarkBrowserLoadSessionsWarm | 28,157 | 4,977 | 85 |
| `User-Facing` | `internal/app/browser` | BenchmarkBrowserOpenConversationWarm | 64,432 | 112,001 | 22 |
| `User-Facing` | `internal/app/browser` | BenchmarkBrowserDeepSearchWarm | 1,430,797 | 9,547 | 237 |
| `User-Facing` | `internal/app/browser` | BenchmarkViewerRenderContent | 1,555 | 0 | 0 |
| `User-Facing` | `internal/app/browser` | BenchmarkViewerSearch | 551.2 | 0 | 0 |
| `User-Facing` | `internal/stats` | BenchmarkComputeOverview/100 | 9,484 | 912 | 5 |
| `User-Facing` | `internal/stats` | BenchmarkComputeOverview/1000 | 98,839 | 912 | 5 |
| `User-Facing` | `internal/stats` | BenchmarkComputeOverview/10000 | 998,021 | 912 | 5 |
| `User-Facing` | `internal/stats` | BenchmarkComputeActivity/1000 | 117,163 | 66,368 | 61 |
| `User-Facing` | `internal/stats` | BenchmarkComputeTokenGrowth/100 | 39,309 | 1,056 | 3 |
| `User-Facing` | `internal/stats` | BenchmarkComputeTokenGrowth/1000 | 387,520 | 1,056 | 3 |
| `User-Facing` | `internal/stats` | BenchmarkComputeStreaks/1000 | 9,058 | 2,304 | 1 |
| `User-Facing` | `internal/stats` | BenchmarkToolAggregation/1000 | 88,054 | 384 | 5 |
| `User-Facing` | `internal/stats` | BenchmarkComputeCache/100 | 10,090 | 10,832 | 7 |
| `User-Facing` | `internal/stats` | BenchmarkComputeCache/1000 | 76,689 | 10,832 | 7 |
| `User-Facing` | `internal/stats` | BenchmarkComputeCache/10000 | 724,312 | 10,832 | 7 |
| `User-Facing` | `internal/stats` | BenchmarkComputePerformance/100 | 60,311 | 33,511 | 139 |
| `User-Facing` | `internal/stats` | BenchmarkComputePerformance/1000 | 522,156 | 55,427 | 139 |
| `User-Facing` | `internal/stats` | BenchmarkComputePerformanceWithSequence/100 | 70,984 | 51,540 | 175 |
| `User-Facing` | `internal/stats` | BenchmarkComputePerformanceWithSequence/1000 | 583,704 | 73,457 | 175 |
| `User-Facing` | `internal/stats` | BenchmarkCollectPerformanceSequenceSessions/100 | 27,708 | 41,296 | 433 |
| `User-Facing` | `internal/stats` | BenchmarkCollectPerformanceSequenceSessions/1000 | 289,485 | 414,353 | 4,333 |
| `User-Facing` | `internal/app/stats` | BenchmarkStatsOverviewRender | 106,384 | 70,857 | 601 |
| `User-Facing` | `internal/app/stats` | BenchmarkStatsHeatmapRender | 8,269 | 13,040 | 65 |
| `User-Facing` | `internal/app/stats` | BenchmarkStatsHistogramRender | 60,651 | 16,216 | 390 |
| `User-Facing` | `internal/app/stats` | BenchmarkStatsCacheRender | 487,321 | 268,785 | 3,273 |
| `User-Facing` | `internal/app/stats` | BenchmarkStatsPerformanceRender | 112,504 | 83,150 | 651 |
| `App-Triggered Maintenance` | `internal/source/claude` | BenchmarkCanonicalStoreScanSessions | 8,232,660 | 3,399,904 | 29,991 |
| `App-Triggered Maintenance` | `internal/source/claude` | BenchmarkCanonicalStoreParseConversationWithSubagents | 2,124,857 | 1,104,916 | 16,823 |
| `App-Triggered Maintenance` | `internal/source/codex` | BenchmarkScanRollouts | 7,446,045 | 7,001,380 | 88,021 |
| `App-Triggered Maintenance` | `internal/source/codex` | BenchmarkLoadConversation | 219,489 | 122,364 | 1,187 |
| `App-Triggered Maintenance` | `internal/canonical` | BenchmarkCanonicalStoreFullRebuild | 44,870,289 | 21,992,237 | 369,916 |
| `App-Triggered Maintenance` | `internal/canonical` | BenchmarkCanonicalStoreIncrementalRebuild | 13,684,552 | 4,463,144 | 65,960 |
| `App-Triggered Maintenance` | `internal/canonical` | BenchmarkCanonicalStoreParseConversations | 6,180,434 | 7,396,912 | 100,585 |
| `App-Triggered Maintenance` | `internal/archive` | BenchmarkCollectFilesToSync | 5,488,254 | 603,879 | 4,452 |
| `App-Triggered Maintenance` | `internal/archive` | BenchmarkStreamImportAnalysis | 5,201,632 | 572,437 | 4,214 |
| `Diagnostic Internal` | `internal/canonical` | BenchmarkCanonicalStoreListCold | 1,537,318 | 1,178,759 | 23,326 |
| `Diagnostic Internal` | `internal/canonical` | BenchmarkCanonicalStoreListWarm | 239.1 | 240 | 2 |
| `Diagnostic Internal` | `internal/canonical` | BenchmarkCanonicalStoreSearchChunkCountQuery | 4,933 | 400 | 13 |
| `Diagnostic Internal` | `internal/canonical` | BenchmarkCanonicalStoreDeepSearch | 1,387,613 | 6,952 | 192 |
| `Diagnostic Internal` | `internal/canonical` | BenchmarkCanonicalStoreLoadTranscript | 206,548 | 668,136 | 636 |

Notes:
- Benchmarks live with the package that owns the runtime path.
- `PERF_BASELINE.md` should always include the full benchmark suite, even
  when the benchmark code is split across packages.
- The benchmark commands above must be run sequentially. Do not parallelize
  benchmark collection across packages, terminals, or CI jobs when refreshing
  this baseline.
- `BenchmarkBrowserLoadSessionsCold` measures the app browser load path with a
  cold canonical store instance.
- `BenchmarkBrowserLoadSessionsWarm` measures the actual TUI session-list load
  path: `Store.List`, browser-level top-slice clone, display precompute, and
  timestamp sort.
- `BenchmarkBrowserOpenConversationWarm` measures the actual app open-command
  path after the browser list has loaded.
- `BenchmarkBrowserDeepSearchWarm` measures the actual browser deep-search
  command path after the browser list has loaded.
- `BenchmarkComputeOverview`, `BenchmarkComputeActivity`,
  `BenchmarkComputeTokenGrowth`, `BenchmarkComputeStreaks`,
  `BenchmarkToolAggregation`, `BenchmarkComputeCache`,
  `BenchmarkComputePerformance`, `BenchmarkComputePerformanceWithSequence`,
  and `BenchmarkCollectPerformanceSequenceSessions` cover the backend
  aggregation and transcript-sequence work behind the fullscreen stats view,
  including the performance scorecard and cache metrics tab.
- `BenchmarkStatsOverviewRender`, `BenchmarkStatsHeatmapRender`,
  `BenchmarkStatsHistogramRender`, `BenchmarkStatsCacheRender`, and
  `BenchmarkStatsPerformanceRender` isolate the stats-view render paths that
  shape the TUI output once the snapshot is ready.
- The five `internal/app/stats` render rows are not comparable with the
  April 19 refresh, which measured an empty time window: the bench model's
  30d range followed the wall clock while the generated sessions end on
  2026-03-07, so from early April every render ran on zero sessions. The
  bench model has been anchored to the latest generated session since
  October 26, 2026. The figures recorded that day came from an AMD Ryzen 5
  PRO 3600, linux/amd64; this refresh is their first Apple M4 Pro
  measurement.
- `BenchmarkCanonicalStoreListCold`, `BenchmarkCanonicalStoreListWarm`, and
  `BenchmarkCanonicalStoreSearchChunkCountQuery` are diagnostic internal probes,
  not end-user latency metrics.
- `BenchmarkCanonicalStoreDeepSearch` and
  `BenchmarkCanonicalStoreLoadTranscript` isolate backend costs that sit behind
  the browser deep-search and open-conversation actions.
- `BenchmarkCanonicalStoreIncrementalRebuild` now measures the single-file
  targeted incremental SQLite rebuild path.
- `App-Triggered Maintenance` benchmarks cover sync, import analysis, source
  scans, source transcript loads, and canonical rebuild work initiated by the
  app, but not directly felt as interactive browser/viewer latency.
- Performance refactors should be profile-driven. Do not change code for speed
  until the relevant benchmark and `pprof` output point to the target path.
- The top allocation-byte benchmarks in the current suite are
  `BenchmarkCanonicalStoreFullRebuild`,
  `BenchmarkViewerRenderContentLedger` (a cold render on every iteration),
  `BenchmarkCanonicalStoreParseConversations`,
  `BenchmarkScanRollouts`,
  `BenchmarkCanonicalStoreIncrementalRebuild`, and
  `BenchmarkCanonicalStoreScanSessions`.
- Use `go test -memprofile -memprofilerate=1` followed by
  `go tool pprof -top -sample_index=alloc_space` when a focused allocation
  profile is needed for `BenchmarkCanonicalStoreFullRebuild`.
- `go test -memprofile` captures benchmark setup allocations too, so helper
  functions such as `benchSessionJSONLLongConversation`,
  `makeBenchRawArchive`, `benchRolloutJSONL`, `makeBenchRawCodexCorpus`, and
  `newViewerModel` can appear in profiles alongside product hot paths.
- This December 1 full-suite refresh supersedes the previous baseline in
  this file and was captured ahead of the v0.5.0 tag. It is the first
  refresh where every row, including the stats render and Context Growth
  rows, comes from the same machine. When a refresh follows a toolchain or
  OS upgrade, re-measure the previous tag on the same day before reading a
  ns/op movement as a code change.
- Refresh this file whenever benchmark commands or meaningful results change.

## Context Growth Benchmarks

The Turn Ledger and the Context Dock added the benchmarks below. They were
first captured on AMD Ryzen 5 PRO 3600, linux/amd64; the figures here are
from the December 1 refresh on Apple M4 Pro, darwin/arm64, like the table
above.

| Package | Benchmark | ns/op | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| `internal/conversation` | BenchmarkContextSeries/1000 | 9,176 | 24,528 | 9 |
| `internal/conversation` | BenchmarkContextSeries/10000 | 97,763 | 393,168 | 14 |
| `internal/app/elements` | BenchmarkRenderContextDock/40 | 114,012 | 41,276 | 638 |
| `internal/app/elements` | BenchmarkRenderContextDock/400 | 321,872 | 87,057 | 2,296 |
| `internal/app/browser` | BenchmarkViewerRenderContentLedger/ledger=false | 4,730,165 | 8,266,695 | 20,367 |
| `internal/app/browser` | BenchmarkViewerRenderContentLedger/ledger=true | 5,025,760 | 8,932,660 | 20,416 |
| `internal/app/browser` | BenchmarkViewerDockView | 131,085 | 54,350 | 732 |

- `BenchmarkContextSeries` builds the series from 1,000 and 10,000 messages in
  one pass; it runs once per loaded transcript, never while rendering.
- `BenchmarkViewerRenderContentLedger` drops the render cache on every
  iteration (200 requests, tools and results shown) and compares the cold
  render with the ledger off and on. Annotated role headers are cached by
  annotation, so toggles after the first render cost about 6% more. The very
  first render of that conversation with the ledger on is slower because
  every annotated header is built once; on the AMD Ryzen machine it measured
  `15.7 ms` against `9.5 ms`, about 65% more. That figure has not been
  re-measured on Apple M4 Pro.
- `BenchmarkViewerDockView` is the per-scroll cost of redrawing the dock; only
  the cursor and the readout change, the column layout is cached on the viewer.
- `BenchmarkViewerRenderContent` serves the render cache and does not exercise
  the ledger; on December 1 it measured `1,463` ns/op on the v0.4.0 source
  and `1,555` ns/op on this release, with `0` allocs/op both times.
