package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/mattn/go-isatty"

	"github.com/shiftgeist/oc-logline/internal/graph"
	"github.com/shiftgeist/oc-logline/internal/logline"
	"github.com/shiftgeist/oc-logline/internal/opencode"
	"github.com/shiftgeist/oc-logline/internal/render"
	"github.com/shiftgeist/oc-logline/internal/tui"
)

func main() {
	allProjects := flag.Bool("all", false, "include sessions across all projects")
	userOnly := flag.Bool("user", false, "show only user messages")
	oneline := flag.Bool("oneline", false, "show one line per message")
	graphMode := flag.Bool("graph", false, "draw session branch and fork graph")
	var interactive bool
	flag.BoolVar(&interactive, "i", false, "run interactive TUI")
	flag.BoolVar(&interactive, "interactive", false, "run interactive TUI")
	var noPager bool
	flag.BoolVar(&noPager, "no-pager", false, "do not pipe output into a pager")
	flag.BoolVar(&noPager, "no-page", false, "do not pipe output into a pager")
	flag.Parse()

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	dbPath, err := opencode.DefaultDBPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	store := opencode.NewStore(dbPath)
	query := logline.Query{
		Dir:         cwd,
		AllProjects: *allProjects,
	}

	if interactive {
		m := tui.New(store, query, tui.Options{
			UserOnly: *userOnly,
			Oneline:  *oneline,
			Graph:    *graphMode,
		})

		finalModel, err := tea.NewProgram(m).Run()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		res, ok := finalModel.(tui.Model)
		if !ok || res.ChosenSession == nil {
			return
		}

		if err := handover(*res.ChosenSession); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if err := runLog(store, query, *userOnly, *oneline, *graphMode, noPager); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runLog(source logline.Source, query logline.Query, userOnly, oneline, graphMode, noPager bool) error {
	feed, err := source.Load(context.Background(), query)
	if err != nil {
		return err
	}

	msgs := feed.Messages
	if userOnly {
		filtered := make([]logline.Message, 0, len(msgs))
		for _, m := range msgs {
			if m.AuthorKind == logline.AuthorUser {
				filtered = append(filtered, m)
			}
		}
		msgs = filtered
	}
	if len(msgs) == 0 {
		return nil
	}

	var graphRows []graph.Row
	if graphMode {
		graphRows = graph.Build(msgs, feed.Sessions)
	}

	fd := os.Stdout.Fd()
	isTTY := isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
	useColor := isTTY && os.Getenv("NO_COLOR") == ""
	usePager := isTTY && !noPager

	width := 0
	if oneline && isTTY {
		if w, _, sizeErr := term.GetSize(fd); sizeErr == nil && w > 0 {
			width = w
		} else {
			width = 120
		}
	}

	now := time.Now()
	return writePaged(usePager, func(w io.Writer) error {
		for i, msg := range msgs {
			sess := feed.Sessions[msg.SessionID]
			var gr *graph.Row
			if graphMode && i < len(graphRows) {
				gr = &graphRows[i]
			}
			lines := render.FormatEntry(msg, sess, gr, render.Options{
				Oneline:     oneline,
				Graph:       graphMode,
				AllProjects: query.AllProjects,
				Color:       useColor,
				Width:       width,
				IsLast:      i == len(msgs)-1,
				Now:         now,
			})
			for _, line := range lines {
				if _, err := io.WriteString(w, line+"\n"); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
