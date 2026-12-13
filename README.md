# oc-logline

`git log` for OpenCode sessions — browse message history across forks and subagents, and jump straight into any session.

## Install

```sh
go install github.com/shiftgeist/oc-logline@latest
```

## Usage

```sh
oc-logline --interactive --oneline --graph

oc-logline                   # current project (git log format, paged on TTY)
oc-logline --oneline         # one line per message
oc-logline --graph           # show session/subagent/fork rail graph
oc-logline --graph --oneline # compact graph view
oc-logline --all             # all projects
oc-logline --user            # user messages only
oc-logline --no-pager        # print directly without pager
oc-logline -i                # interactive TUI with search and handover to opencode
```

See [SPEC.md](SPEC.md) for full behavior and keybindings.

> **Note:** The code in this repository is made with AI.
