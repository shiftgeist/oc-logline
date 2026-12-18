# oc-logline

**`git log` for OpenCode sessions.** Browse message history across forks and subagents, then jump back into a session from the interactive viewer.

![Compact session graph showing message history across forks and subagents](docs/screenshots/oneline-graph.png)

## Install

```sh
go install github.com/shiftgeist/oc-logline@latest
```

## Quick start

```sh
oc-logline -i --oneline --graph
```

This opens a compact, searchable session graph for the current project. Use the interactive viewer to find a message and return to its session in OpenCode.

## Command examples

| Command                              | What it shows                                                           |
| ------------------------------------ | ----------------------------------------------------------------------- |
| `oc-logline`                         | Current project history in `git log` format, with a pager in a terminal |
| `oc-logline --oneline`               | One line per message                                                    |
| `oc-logline --graph`                 | Session, fork, and subagent relationships                               |
| `oc-logline --graph --oneline --all` | Compact graph across all projects                                       |
| `oc-logline --user`                  | User messages only                                                      |
| `oc-logline --no-pager`              | History printed directly without a pager                                |

See [SPEC.md](SPEC.md) for full behavior and keybindings.

<details>
<summary>Preview the all-projects graph</summary>

![Compact session graph spanning all projects](docs/screenshots/oneline-graph-all.png)

</details>

Screenshots generated with [freeze](https://github.com/charmbracelet/freeze) by Charm.

> **Note:** The code in this repository is made with AI.
