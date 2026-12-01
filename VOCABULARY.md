# càrn Vocabulary

Use these terms when referring to different parts of the project in prompts.

## Data Concepts

| Term | What it means |
|---|---|
| **Session** | A single `.jsonl` file from `~/.claude/projects/`. One continuous Claude interaction. Has metadata (`sessionMeta`) and optionally full messages (`sessionFull`). |
| **Conversation** | A group of sessions sharing the same **slug** + **project**. The primary browsable unit. Can have multiple "parts" (sessions). |
| **Slug** | User-assigned name for a session (from the JSONL). Used to group sessions into conversations. Falls back to first message or "untitled". |
| **Project** | The source directory a session was started from. Derived from the encoded path under `~/.claude/projects/`. |
| **Message** | A single turn in the transcript — either `user` or `assistant` role. Contains text, thinking, tool calls, tool results, and plans. |
| **Message Visibility** | Canonical visibility state for a message. Visible messages participate in default rendering, counts, and search; hidden system messages are preserved but suppressed by default. |
| **Hidden System Message** | A provider bootstrap or transport record preserved in canonical transcripts with hidden visibility. It can be shown with the viewer system toggle but does not affect default previews or search. |
| **Sidechain** | A background message stream (marked `isSidechain`). Not part of the main conversation flow. Counted separately in `mainMessageCount`. Can be hidden in the viewer. |
| **Subagent** | A spawned child session (`isSubagent: true`). May be shown standalone or grouped into the parent conversation, depending on provider-owned projection. |
| **Agent Divider** | A synthetic message (`isAgentDivider`) injected when subagent transcripts are merged into the parent via **projection**. Renders as a horizontal rule. |
| **Plan** | A structured document extracted from `ExitPlanMode` tool results. Has a `filePath` and `content`. Deduplicated by path (last write wins). |
| **Tool Call** | An assistant's invocation of a tool — `name` + optional `summary`. |
| **Tool Result** | The output returned to the user message — `toolName`, `content`, `isError`, and optionally a `structuredPatch` (for Edit diffs). |
| **Token Usage** | Input/output/cache token counts per message, aggregated per session as `totalUsage`. |
| **Normalized Action** | A provider-neutral classification of model work such as `read`, `search`, `mutate`, `rewrite`, `execute`, `test`, `build`, `web`, `plan`, `delegate`, or `other`. Derived from provider-specific tool calls and command payloads. |
| **Tool Counts** | A map of tool name → invocation count per session. Tracks call volume only; see **Tool Outcome** for success/error/rejection breakdown. |
| **Tool Outcome** | Per-tool success, error, and rejection counts derived from transcript tool results. Distinct from Tool Counts which only tracks invocations. Persisted in the canonical store during rebuild. |
| **Outcome Proxy** | A transcript-derived approximation of task success, such as first-pass resolution or correction burden, used when no external correctness label exists. |
| **Tool Rejection** | A user-rejected tool call, detected by "user rejected" in the error content of a tool result. Counted separately from generic errors in stats. |
| **Recency Hint** | A relative time string ("5m ago", "3h ago", "7d ago") shown alongside timestamps in the browser list and conversation headers. |

## Pipeline & Storage

| Term | What it means |
|---|---|
| **Archive** | The local cache directory (`~/.local/share/carn/`). Everything processed lives here. |
| **Source** | The raw input directory (`~/.claude/projects/`). Never modified. |
| **Sync** | Copying changed `.jsonl` files from **source** to `archive/provider/raw/`. A file "needs sync" if source is newer or different size. |
| **Scan** | Fast one-pass metadata extraction from JSONL files → `scannedSession`. No full message parsing. |
| **Parse** | Full detailed reading of a session → `sessionFull` with all messages. Slower than scan. |
| **Group** | Organizing scanned sessions by `groupKey` (dirName + slug) into conversations. |
| **Projection** | Converting intermediate `parsed*` types to final types (`message`, `toolCall`, etc.), including merging subagent transcripts at the right anchor point. |
| **Canonical Store** | The binary cache (`archive/store/v1/`) — the authoritative processed view of all data. |
| **Catalog** | `catalog.bin` — the index of all conversations with metadata. Enables fast listing without loading transcripts. |
| **Transcript** (file) | `transcripts/<key>.bin` — a single conversation's full `sessionFull`, loaded on demand. |
| **Search Corpus** | `search.bin` — chunked text index of all conversations for deep search. Made of `searchUnit`s (160-char chunks with 48-char overlap). |
| **Rebuild** | Regenerating the canonical store. Can be **full** (everything from scratch) or **incremental** (reuse unchanged transcripts). |
| **Ref** (`conversationRef`) | A stable identifier for a conversation: `provider` + `id`. Used as cache key and for loading transcripts. |
| **Provider Backend** | A source-specific implementation for one provider (for example Claude or Codex) that owns raw scan/load logic and provider-owned actions like resume. |
| **Resume Target** | The generic canonical data needed to reopen a session: `provider`, `id`, and `cwd`. The app passes this to a provider backend instead of constructing provider-specific CLI commands itself. |
| **Module** | An ownership package under `internal/`, measured as one directory with direct Go files. Used by the complexity guard to track package-level source totals separately from file-level hotspots. |
| **Format Drift** | A raw-source schema change detected during scan, such as an unknown field, record type, or content block type. Logged as a warning and surfaced to the UI after import. |
| **Drift Report** | The deduplicated set of **format drift** findings collected during one provider scan or rebuild pass. |
| **Provider Reports** | A provider-keyed wrapper that aggregates one report per source backend, used for rebuild warnings such as drift and malformed raw data. |
| **Malformed Raw Data** | A provider-owned raw session or rollout file that cannot be scanned or parsed reliably, for example truncated JSON or missing required metadata. Rebuild records a warning, skips the affected item, and keeps processing the rest of the store. |
| **Rebuild Warning** | A non-fatal issue surfaced after import or resync, such as **format drift** or skipped **malformed raw data**. Rebuild warnings are shown in notifications instead of failing the whole rebuild. |
| **Known Schema** | The provider-owned compile-time set of fields and type values considered expected by drift detection. |
| **Known Schema Extras** | A provider-owned documented catalog of observed raw-source fields or type values that are intentionally tolerated by drift detection even though the app does not yet model them. Each entry includes a description, future-use note, and example. |

## Import Wizard (first screen)

| Term | What it means |
|---|---|
| **Import Overview** | The initial TUI wizard that syncs files and builds the store. |
| **Phase** | The wizard progresses through: `analyzing` → `ready` → `syncing` → `done`. |
| **Sync Activity** | The active work inside the syncing phase: raw-file sync or local-store rebuild. |
| **Status Pill** | The colored badge showing current phase ("Analyzing", "Ready to Import", "Importing", "Complete"). |
| **Context Block** | Shows source and archive directory paths. |
| **Config File** | The user-scoped `config.toml` file resolved from the operating system config directory. |
| **Config Status** | The import overview config state: `missing`, `loaded`, or `invalid`. |
| **Summary Block** | Metrics: project count, file count, conversation count. |
| **Detail Tokens** | Phase-specific stats (new/update/current counts, copied/failed/elapsed). |
| **Activity Block** | The syncing-phase status area. Raw-file sync shows a progress bar; local-store rebuild shows a spinner + message. |

## Browser (main screen)

| Term | What it means |
|---|---|
| **Browser** | The main view — conversation list + optional transcript pane. |
| **List Pane** | The left-side scrollable list of conversations. |
| **Transcript Pane** | The right-side (or fullscreen) conversation viewer. |
| **Focus** | Which pane receives keyboard input — `focusList` or `focusTranscript`. Toggled with Tab. |
| **Transcript Mode** | Layout state: `closed` (list only), `split` (side-by-side), `fullscreen` (transcript only). |
| **Delegate** | The renderer for individual list items. Controls title, description, match highlighting. |
| **Footer** | The bottom 2-line status bar. Top row: help hints or search input. Bottom row: status info and scroll %. |
| **Notification** | Transient message in the footer — `info` (gray, 3s), `success` (green, 3s), or `error` (red, 5s). |

## Stats View

| Term | What it means |
|---|---|
| **Stats View** | A fullscreen analytics screen opened from the browser. Shows aggregate usage data across sessions instead of a single transcript. |
| **Time Range** | The active date window applied across all stats tabs. Predefined ranges: 7d, 30d, 90d, and All. |
| **Split Dimension** | The single dataset axis (Provider, Version, Model, or Project) selected from the filter overlay's Split-by row. When active it splits supported chart series; when off, charts render as a single series. |
| **Split Series** | One labeled, colored data series produced by splitting a metric along the active Split Dimension. Carries a key string, label, color, and payload. |
| **Split Daily Series** | A split-aware time series made of one scalar value per calendar day bucket for each **Split Key**. Missing split values are omitted from a day instead of reserving placeholder bars. |
| **Split Key** | The string value extracted from a session for the active Split Dimension (for example a version label or model name). Used as the map key in split-aware computations. |
| **Snapshot** | The precomputed bundle of stats data for the current filters + time range. Contains tab-specific aggregates for overview, activity, sessions, tools, cache, and performance. |
| **Summary Chip** | A compact stats metric rendered as `label value` at the top of a tab, for example `sessions 42` or `error rate 3.2%`. |
| **Heatmap** | A weekday × hour grid (7 rows × 24 columns) showing session density. Darker cells mean more sessions in that slot. Empty hours are compressed. |
| **Histogram** | A bucketed bar chart for distributions: session duration, message count, or tool calls per session. |
| **Streak** | Consecutive calendar days with at least one session. Tracked as current streak and longest streak. |
| **Active Days / Total Days** | Active days is the count of calendar days with at least one session. Total days is the span from first to last session. |
| **Token Trend** | Direction (up/down/flat) and percent change in token usage over the selected time range, shown in the overview tab. |
| **Tool Category Share** | Breakdown of tool usage by category: read, write, and bash. Shown as proportional shares in the tools tab. |
| **Abandoned Session** | A session with fewer than 3 messages or a duration under 1 minute. Counted separately in the sessions tab. |
| **Error Rate / Rejection Rate** | Fraction of tool calls that returned an error or were rejected by the user, respectively. Shown in the tools tab. |
| **Performance Scorecard** | A stats view that summarizes model behavior and quality trends across multiple lanes instead of a single raw metric. |
| **Performance Lane** | One dimension of the performance scorecard such as outcome, discipline, efficiency, or robustness. |
| **Context Pressure** | Signals that a conversation is near model-context limits, such as compaction events, high prompt growth, or large context-window utilization. |
| **Cache Hit Rate** | Share of prompt tokens served from cache (`CacheRead / PromptTokens`). Higher means less redundant computation. |
| **Cache Miss Rate** | Share of prompt tokens not cached (`Input / PromptTokens`). The expensive part — miss cost scales with context window size. |
| **Cache Reuse Ratio** | How many times each written cache token is read back (`CacheRead / CacheWrite`). Measures cache ROI. |
| **Cache Segment** | Cache metrics split by session type: main thread (1 h cache TTL) vs. subagent (5 min cache TTL). |
| **Cache Duration Bucket** | Average cache hit rate and miss cost grouped by session duration. Shows whether longer sessions maintain or lose cache efficiency. |
| **Metric Detail Lane** | A pinned lane below the scrolling chart area that expands the currently selected metric with extra context, split details, and a "hidden content" rule when applicable. |
| **Split-by Row** | A row inside the filter overlay that lets the user pick or clear the active **Split Dimension** without leaving the overlay. |
| **First-turn Cold Cache Lane** | A Cache-tab lane that tracks first-turn cold cache behaviour split by Claude version, isolating cache-miss cost before warm turns start repaying the write. |

## Search

| Term | What it means |
|---|---|
| **Metadata Search** | Default mode. Fuzzy matches on conversation title + description (model, tools, first message). Fast, client-side. |
| **Deep Search** | Full-text search across all message content via the search corpus. Toggled with `Ctrl+S`. |
| **Search Preview** | A context snippet (96 runes) around the match, shown in the list description during deep search results. |
| **Debounce** | 200ms delay before deep search fires, to avoid CPU hammering while typing. |
| **Match Ranges** | Character indices of query hits, used for highlighting matched text in list items. |

## Release & Distribution

| Term | What it means |
|---|---|
| **Homebrew Tap** | The separate Git repository that stores carn's Homebrew recipe file and is published on tagged releases. |
| **Source Formula** | A Homebrew formula that downloads a tagged carn source archive and builds the `carn` binary locally with Go instead of installing a prebuilt binary artifact. |

## Viewer (transcript reading)

| Term | What it means |
|---|---|
| **Viewer** | The read-only transcript display component. |
| **Viewport** | The scrollable content area within the viewer. |
| **Segment** | A visual chunk of the transcript. Types: `segmentRoleHeader`, `segmentMarkdown`, `segmentThinking`, `segmentThinkingUnavailable`, `segmentToolCall`, `segmentToolResult`, `segmentContextReset`. |
| **Role Header** | A divider line ("User" or "Assistant") separating turns. |
| **Thinking Block** | Claude's extended thinking, rendered with a left `▎` border. |
| **Thinking Unavailable Note** | A Codex-only transcript block shown when reasoning existed for a reply but no readable thinking summary was stored. |
| **Initial Prompt** | The first user message, rendered with a distinctive left `▎` border. |
| **Toggles** | Visibility controls: `t` thinking, `T` tools, `R` tool results, `m` system messages, `p` plans, `s` sidechains, `C` **Turn Ledger**, `c` **Context Dock**. |
| **Transcript Search** | `/` within the viewer — searches the rendered transcript text. `n`/`N` to navigate matches. |
| **Selection Mode** | A viewer sub-mode that lets users select a range of rendered transcript text with the keyboard and copy a cleaned, marker-free version to the clipboard. |

## Context Growth

| Term | What it means |
|---|---|
| **Context Step** | One main-thread model request with recorded usage. Its size is `Usage.PromptTokens()` of the assistant message that carries the usage (input + cache write + cache read). |
| **Context Series** | The ordered Context Steps of a conversation plus the resolved context window. Built once per loaded transcript from messages only, so it never depends on viewer toggles. |
| **Context Growth** | Difference between a step's prompt tokens and the previous step's. The growth *after* a step is caused by that step's tool results, its own output, and any user message before the next step. |
| **Context Window** | The model's maximum context. Recorded by Codex (`model_context_window`); resolved from a tier table for Claude. |
| **Context Reset** | A step whose prompt tokens dropped sharply from the previous step (compaction, new session part). |
| **Notable Step** | A step whose incoming growth is at least the growth-tag threshold, or a Context Reset. Target of `[` / `]`. |
| **Turn Ledger** | Inline context annotations in the transcript: role-header annotation, Growth Tags, Context Reset divider. Toggle `C`. |
| **Growth Tag** | Right-aligned `+N` label on the tool-call line whose results caused a notable growth. |
| **Context Dock** | Fullscreen-only panel below the transcript viewport showing the Context Series as bars, a scroll-synced cursor and a readout. Toggle `c`. |
| **Context Line Map** | Per-render mapping from rendered transcript line to message index. Lets both views find the step under any line, and keeps the reader's position when a toggle rebuilds the content. |
| **Request Window** | The assistant messages a provider loader creates between two counted token reports (or since the last user message). The report that closes the window is attached once, to the window's first assistant message. |

`Context Pressure` (see Stats View) also names the ≥80%-of-window colour used by both views.

## Conversation Header (top of transcript)

| Term | What it means |
|---|---|
| **Badge** | Colored pill label: "subagent", "N parts", "N plans". |
| **Chip** | A label:value pair in the metadata row: "model claude-opus", "branch main", "msgs 45/120", "tokens 15k". |
| **Summary Chips** | First row: model, version, branch, duration, message counts, token count. |
| **Timing Chips** | Second row: started, last activity, resume ID. |
| **Tool Count Chips** | Row showing top tool invocations: "bash:5 grep:3 read:12". |

## Visual Primitives

| Term | What it means |
|---|---|
| **Theme** | The explicit UI color-and-style bundle passed into TUI render paths instead of reading package-global palette state. |
| **Framed Pane** | A bordered box with a title badge in the top border: `╭─ Title ──╮`. Used for list and transcript. |
| **Framed Box** | Like framed pane but non-scrollable. |
| **Inset Box** | Rounded border with padding, no custom title bar. Used for plan display. |
| **Chrome** | Non-content decoration: borders + footer. `framedChromeHeight = 4` (top border + 2 footer rows + bottom border). |
| **Key Hint** | Footer text where the key name is highlighted white: "Press `Enter` to open". |
| **Pane Fit** | The rule that no rendered transcript line is wider than the pane's content width, measured the way it is drawn. Tabs become spaces up to the next 4-column tab stop before anything is measured; lines break at spaces and only a word longer than the pane is cut. Every segment renderer fits its own lines, so the viewport never scrolls sideways. |

## Testing

| Term | What it means |
|---|---|
| **Test Utility** | A shared test-only helper used across packages for assertions or small adapter functions that are not tied to one package's behavior. |
| **Coverage Snapshot** | The statement-weighted coverage totals computed from one `go test` coverprofile run for the whole repo and for each package with statements. |
| **Coverage Baseline** | The committed coverage snapshot stored in `COVERAGE_BASELINE.json`. The canonical test command compares the current snapshot against it and fails when coverage drops. |
