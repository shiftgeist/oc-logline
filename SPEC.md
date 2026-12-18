# oc-logline

A `git log` for OpenCode message history across sessions and projects, with an optional interactive Bubble Tea v2 TUI (`-i`) for searching and handing over into `opencode`.

## Goals

- Render OpenCode messages chronologically across combined sessions in `git log` style, supporting `--oneline` and `--graph` independently.
- Behave like `git log` by default: page output on a TTY (unless `--no-pager` / `--no-page`), or emit plain text without ANSI escapes when piped.
- Default to the current project (based on `cwd`), with an option to include all projects.
- Provide an interactive TUI (`-i` / `--interactive`) to filter/search messages, toggle views, and hand over from any selected message straight into `opencode --session <id>`.
- Keep data retrieval behind a source interface so non-OpenCode session sources (like Claude Code, Codex, etc.) can be added later without coupling rendering or the TUI to SQLite.

## Non-Goals (v1)

- Parsers for tools other than OpenCode
- Sending prompts or editing sessions
- Expanding/collapsing entries in `--oneline` mode
- Displaying tool calls or reasoning blocks
- Live auto-updating / tailing (manual refresh only)

## Tech Stack & Distribution

- **Language & Module:** Go (`github.com/shiftgeist/oc-logline`, v1 — drop `/v2` from `go.mod`)
- **TUI:** `charm.land/bubbletea/v2`
- **Storage:** Read-only pure-Go SQLite (`modernc.org/sqlite`, zero CGO) for simple `go install` and GitHub-hosted single-binary builds

## Data Source (OpenCode)

- Reads `~/.local/share/opencode/opencode.db` in read-only mode (respecting XDG data dir if set).
- Queries v2 tables (`session_v2`, `session_message`, `session_part`, `project`, `project_directory`), which already include migrated v1 sessions:
  - **Messages:** Only `user` and `assistant` messages that contain text (`user`: `data.text`; `assistant`: text from `session_part` / `data.content`). Assistant messages with only tool calls and no text are skipped.
  - **Author:** `you` for `user` messages; model ID with non-default variant (e.g. `data.model.id` or `data.model.id#variant`) for `assistant` messages.
  - **Branches:** Derived from `session_v2`:
    - New root session (`parent_id IS NULL` and `fork_session_id IS NULL`) starts a new branch.
    - Subagent child session (`parent_id`) branches from its parent session.
    - Forked session (`fork_session_id` + `fork_boundary.messageID`) branches from the target session at the fork point.
  - **Project scoping:** Matches `cwd` against `project.worktree`, `project_directory.directory`, and `session_v2.directory`.

## Display Formats

### Default (`git log` mode)

```text
session <session-id> (<session-title>)
Author: <author>
Date:   <Mon Jan 2 15:04:05 2006 -0700>

    <message body>
```

When `--all` is active, `[<project>]` is included before `(<session-title>)`.

### `--oneline`

```text
<short-session-id> (<session-title>) <message-excerpt> (<author>, <relative-time>)
```

- **Short session ID:** Truncated `session_v2.id` (after `ses_` prefix).
- **Session title:** `session_v2.title` (with `[<project>]` when `--all` is active).
- **Message excerpt:** Single-line, whitespace-collapsed (truncated to terminal width on TTYs).
- **Author & time:** Dimmed `(you, 5m ago)` or `(claude-sonnet-5, 5m ago)`.

### `--graph`

Prepends a multi-session rail graph (`●`, `│`, `├`, `┤`, `┼`, `/`, `\`) to either default multi-line entries (with continuation rails down every line of the entry) or `--oneline` rows.

## CLI Interface

```text
oc-logline [--all] [--user] [--oneline] [--graph] [-i | --interactive] [--no-pager | --no-page]
```

- `--all`: Show sessions across all projects instead of scoping to the current project.
- `--user`: Show only `user` messages.
- `--oneline`: Render one line per message.
- `--graph`: Draw session branch/fork rails.
- `-i`, `--interactive`: Launch the interactive Bubble Tea v2 TUI.
- `--no-pager`, `--no-page`: Print directly to stdout without invoking a pager.

## Pager & Output Behavior

- Without `-i`, when stdout is a TTY and `--no-pager`/`--no-page` is not set, output is colored and piped to `$PAGER` (defaulting to `less` with `LESS=FRX` when `LESS` is unset).
- When stdout is not a TTY (e.g. piped or redirected), output is uncolored plain text with no pager.

## Interactive TUI Controls (`-i` / `--interactive`)

| Key | Action |
| --- | --- |
| `j` / `k`, `↑` / `↓` | Move selection |
| `PgUp` / `PgDn`, `Ctrl+U` / `Ctrl+D` | Half-page scroll |
| `g` / `G` | Jump to top / bottom |
| `/` | Filter messages by text search |
| `o` | Toggle `--oneline` mode |
| `t` | Toggle `--graph` rails |
| `u` | Toggle `user`-only message filter |
| `r` | Reload messages from `opencode.db` |
| `Enter` | Hand over to `opencode --session <id>` in the session's directory and exit `oc-logline` |
| `q` / `Ctrl+C` | Quit |

## Handover Behavior

Pressing `Enter` on a message in `-i` mode restores the terminal, runs `opencode --session <session_id>` with its working directory set to that session's `directory` (via process replacement / `exec` on Unix or spawning and exiting), and does not return to `oc-logline` when OpenCode closes.
