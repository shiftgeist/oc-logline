# oc-logline

A Bubble Tea v2 TUI for browsing OpenCode message history in a `git log --graph --oneline` style feed across sessions and projects, with direct session handover into `opencode`.

## Goals

- Render OpenCode messages chronologically across combined sessions using a `git log --graph --oneline` layout.
- Default to the current project (based on `cwd`), with an option to include all projects.
- Let the user filter/search messages and hand over from any selected message straight into `opencode --session <id>`.
- Keep data retrieval behind a source interface so non-OpenCode session sources (like Claude Code, Codex, etc.) can be added later without coupling the TUI to SQLite.

## Non-Goals (v1)

- Parsers for tools other than OpenCode
- Sending prompts or editing sessions
- Expanding/collapsing full message bodies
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
  - **Author:** `you` for `user` messages; model ID (e.g. `data.model.id`) for `assistant` messages.
  - **Branches:** Derived from `session_v2`:
    - New root session (`parent_id IS NULL` and `fork_session_id IS NULL`) starts a new branch.
    - Subagent child session (`parent_id`) branches from its parent session.
    - Forked session (`fork_session_id` + `fork_boundary.messageID`) branches from the target session at the fork point.
  - **Project scoping:** Matches `cwd` against `project.worktree`, `project_directory.directory`, and `session_v2.directory`.

## Display Format

One row per message, modeled after:

```
git log --graph --format='%h %C(auto)%d%C(reset) %s %C(dim)(%an, %ar)%C(reset)'
```

Each line shows:

```
<graph> <short-session-id> (<session-title>) <message-excerpt> (<author>, <relative-time>)
```

- **Graph:** Multi-session rail graph (`*`, `|`, `/`, `\`) showing combined sessions, subagent branches, and forks over time.
- **Short session ID:** Truncated `session_v2.id` (without or after `ses_` prefix so it remains distinct).
- **Session title:** `session_v2.title` (plus project name when `--all` is active).
- **Message excerpt:** Single-line, whitespace-collapsed, truncated to fit terminal width.
- **Author & time:** Dimmed `(you, 5m ago)` or `(claude-sonnet-5, 5m ago)`.

## CLI Interface

```
oc-logline [--all] [--user]
```

- `--all`: Show sessions across all projects instead of scoping to the current project.
- `--user`: Start with only `user` messages shown.

## TUI Controls

| Key | Action |
| --- | --- |
| `j` / `k`, `↑` / `↓` | Move selection |
| `/` | Filter messages by text search |
| `u` | Toggle `user`-only message filter |
| `r` | Reload messages from `opencode.db` |
| `Enter` | Hand over to `opencode --session <id>` in the session's directory and exit `oc-logline` |
| `q` / `Ctrl+C` | Quit |

## Handover Behavior

Pressing `Enter` on a message restores the terminal, runs `opencode --session <session_id>` with its working directory set to that session's `directory` (via process replacement / `exec` on Unix or spawning and exiting), and does not return to `oc-logline` when OpenCode closes.
