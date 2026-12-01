# carn

A terminal UI for browsing, searching, and managing your local Claude and
Codex session archives.

## What it does

You accumulate hundreds of AI coding sessions across different projects.
They live as raw JSONL files scattered under `~/.claude/projects/` and
`~/.codex/sessions/`. carn indexes them into a local SQLite store and
gives you a fast, searchable TUI to browse conversations, read
transcripts, and **r**esume sessions — without leaving the terminal.

![carn browser](browser.png)

![carn stats dashboard](stats.png)

## Features

**Browsing**

- Conversation list with model, token count, duration, tool usage, and
  git branch
- **f**ilter by provider, project, model, version, git branch, plan
  status, or multi-part conversations — with regex support
- Automatic grouping of related sessions into multi-part conversations
- Subagent detection and display
- Split and fullscreen layout modes with `tab` to switch focus

**Search**

- Search (`/`) — debounced full-text search across all message content
  via the SQLite FTS index; an empty query returns to the full
  conversation list
- Structured filters (`f`) handle provider, project, model, version,
  git branch, plan, and multi-part narrowing
- Search preview snippets in results

**Transcript viewer**

- Markdown rendering with syntax highlighting
- Toggleable sections: **t**hinking blocks, **T**ool calls, tool
  **R**esults, **s**idechain messages, syste**m** messages, **p**lans
- Diff display with colored additions and removals
- **Turn Ledger** (`C`, on by default): every Assistant header shows the
  context size at the start and end of the reply with a gauge and the
  share of the context window, tool calls whose results grew the context
  by a lot carry a right-aligned growth tag (`+31.7k`, `▲ +31.7k` when
  large), and a divider marks where the context dropped (compaction or a
  new session part). The numbers come from the recorded token usage and do
  not change with the thinking, tool, result, system or sidechain toggles
- **Context Dock** (`c`, fullscreen only): a bar chart of the context size
  of every model step with a cursor that follows the scroll position, a
  readout for the step under it, and `[` / `]` to jump between the steps
  where the context grew or reset
- Search within transcript (`/`) with **n**ext / **N** previous match
  navigation

**Actions**

- **r**esume a session in the original provider with correct working
  directory — works for both Claude and Codex sessions
- Cop**y** to clipboard — pick a target: **c**onversation, **p**lan,
  or **r**aw source files
- **e**xport conversation as Markdown
- **o**pen conversation, plan, or raw files in `$EDITOR`
- **R**esync from source directories without restarting

**Stats**

- Fullscreen analytics dashboard (`S` from the browser)
- Six tabs: Overview, Activity, Sessions, Tools, Cache, Performance —
  switch with `ctrl+f` / `ctrl+b`
- Time range selector (`r`): 7d, 30d, 90d, all
- Filter overlay (`f`) narrows by provider, project, model, version, and
  more — with a **Split by** row that re-renders supported charts as
  stacked series grouped by Provider, Version, Model, or Project
- Tokens by model, project, and (provider, version) charts, plus a
  heaviest session table — press `enter` on the selected row to open it
- Daily activity line chart and weekday × hour heatmap
- Session duration and message-count histograms, prompt growth and
  billed-tokens-per-turn lanes with cyclable `avg` / `p50` / `p95` /
  `p99` / `max` modes
- Tool call shares, error and rejection rates
- Cache lanes: daily rate, main vs subagent, reuse and hit rate by
  duration, first-turn cold cache by Claude version
- Performance scorecard with outcome, discipline, efficiency, and
  robustness lanes
- Pinned **Metric detail** lane below the charts that explains the
  selected lane; move focus with `h` / `l`, cycle the lane metric with
  `m` where supported

**First launch**

On first run, carn shows an import overview with source and archive paths,
configuration status, and file counts. Press `enter` to import, or
**c**onfigure settings before proceeding.

## Installation

### Homebrew (macOS and Linux)

```bash
brew install rkuska/carn/carn
```

The Homebrew tap installs a source formula and builds `carn` locally with Go.

### Binary download

Download a pre-built binary from
[Releases](https://github.com/rkuska/carn/releases) and place it in your
`$PATH`.

### From source

Requires Go 1.25.2 or later. SQLite is bundled — no external dependencies.

```bash
go install github.com/rkuska/carn@latest
```

Or build manually:

```bash
git clone https://github.com/rkuska/carn
cd carn
go build -o carn .
```

On first launch, carn scans source directories and builds its canonical
store at `~/.local/share/carn/`. Subsequent launches detect changes and
rebuild incrementally.

## Configuration

Configuration is optional. All settings have sensible defaults.

Create a config file at `~/.config/carn/config.toml`
(or `$XDG_CONFIG_HOME/carn/config.toml`):

```toml
# Source and archive directory paths.
[paths]
# archive_dir = "~/.local/share/carn"
# claude_source_dir = "~/.claude/projects"
# codex_source_dir = "~/.codex/sessions"
# log_file = "~/.local/state/carn/carn.log"

# Display preferences.
[display]
# Go time format for timestamps shown in headers and metadata.
# timestamp_format = "2006-01-02 15:04"

# Number of loaded transcripts to keep in the browser cache.
# browser_cache_size = 20

# Search behavior.
[search]
# Milliseconds to wait before triggering a deep search query.
# deep_search_debounce_ms = 200

# Logging behavior.
[logging]
# Log verbosity: debug, info, warn, error.
# level = "info"
# Maximum log file size in megabytes before rotation.
# max_size_mb = 10
# Number of rotated log files to keep.
# max_backups = 3
```

Set `DEBUG=1` to force debug-level logging.

## Keybindings

Press `?` at any time to open the help overlay.

### Browser

| Key | Action |
|---|---|
| `j` / `k` | Move up / down |
| `gg` / `G` | Jump to top / bottom |
| `ctrl+f` / `ctrl+b` | Page down / up |
| `enter` | Open conversation |
| `/` | Search conversations |
| `ctrl+l` | C**l**ear active search |
| `f` | **f**ilter dialog |
| `O` | Toggle fullscreen / split layout |
| `tab` | Toggle focus between list and transcript |
| `r` | **r**esume session in provider |
| `S` | **S**tats dashboard |
| `R` | **R**esync conversations from source |
| `o` | **o**pen session in editor |
| `?` | Help |
| `q` / `ctrl+c` | Quit |

### Transcript viewer

| Key | Action |
|---|---|
| `j` / `k` | Scroll up / down |
| `gg` / `G` | Jump to top / bottom |
| `ctrl+f` / `ctrl+b` | Page down / up |
| `/` | Search transcript |
| `n` / `N` | **n**ext / previous match |
| `t` | Toggle **t**hinking blocks |
| `T` | Toggle **T**ool calls |
| `R` | Toggle tool **R**esults |
| `p` | Toggle **p**lans |
| `s` | Toggle **s**idechain messages |
| `m` | Toggle syste**m** messages |
| `C` | Toggle the Turn Ledger (context notes on assistant headers) |
| `c` | Toggle the Context Dock (fullscreen only) |
| `[` / `]` | Jump to the previous / next notable context step |
| `v` | Toggle selection mode — hide borders for clean mouse copy |
| `y` | Cop**y** — choose target: conversation, plan, or raw |
| `o` | **o**pen — choose target: conversation, plan, or raw |
| `e` | **e**xport as Markdown |
| `r` | **r**esume session |
| `q` / `esc` | Back to browser |

Every transcript line is fitted to the pane: long lines wrap at spaces, a
word longer than the pane is cut, and tabs are drawn as spaces up to the
next 4-column tab stop. Wrapped thinking and tool result rows keep their
left border. The transcript never scrolls sideways.

#### Copying text from the transcript

- `y` copies the visible conversation, a selected plan, or the raw source
  files to the clipboard.
- `v` toggles selection mode — hides pane borders and line padding so you
  can drag with the mouse to select clean text. Long lines wrap to the pane
  width so nothing is cut off; a mouse selection carries a line break at
  each wrap, while `y` copies the original unwrapped text. Press `v` again
  to restore the framed view.
- Native terminal selection is also available as a fallback: hold **Option**
  while dragging on macOS Terminal and iTerm2, or **Shift** while dragging
  on most Linux terminals, to bypass the TUI and select directly.

### Stats view

| Key | Action |
|---|---|
| `ctrl+f` / `ctrl+b` | Next / previous tab |
| `j` / `k` | Scroll content up / down |
| `g` / `G` | Jump to top / bottom |
| `h` / `l` | Move between metric-detail lanes |
| `r` | Time **r**ange selector |
| `f` | **f**ilter and split-by overlay |
| `m` | Cycle **m**etric on the focused lane |
| `enter` | Open focused token-heavy session (overview tab) |
| `?` | Help |
| `q` / `esc` | Back to browser |

### Import overview

| Key | Action |
|---|---|
| `enter` | Import / continue |
| `c` | **c**onfigure settings in `$EDITOR` |
| `?` | Help |
| `q` / `ctrl+c` | Quit |

## How it works

```
Raw sessions (~/.claude/projects/, ~/.codex/sessions/)
  -> Scan and group by project + slug
  -> Parse metadata and messages
  -> Canonical SQLite store (~/.local/share/carn/)
     |- Conversation catalog
     |- Transcript blobs
     |- Full-text search index
  -> TUI browser, viewer, deep search
```

Source directories are never modified. All processed data lives in the
archive directory and can be rebuilt from source at any time.

## Development

Run the canonical test suite with coverage gating:

```bash
go run ./cmd/testsuite
```

Refresh the committed coverage baseline after an intentional increase:

```bash
go run ./cmd/testsuite -update
```

Enable the repo `pre-commit` hook once per clone:

```bash
git config core.hooksPath .githooks
```

The hook runs:

- `go fix ./...`
- `golangci-lint run ./...`
- `GOPLS_LINT` (gopls info-level diagnostics)
- `go run ./cmd/testsuite`

The hook requires a clean working tree before commit because `go fix ./...`
may rewrite tracked files. When it does, the hook stages those `go fix`
changes before running lint and coverage.

When devenv is installed, the hook reruns itself inside `devenv shell`,
which provides Go and the linters from `devenv.nix`. Without devenv, they
must be on `PATH`.

## License

GPL-3.0. See [LICENSE](LICENSE).
