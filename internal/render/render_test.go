package render

import (
	"strings"
	"testing"
	"time"

	"github.com/shiftgeist/oc-logline/internal/graph"
	"github.com/shiftgeist/oc-logline/internal/logline"
)

func TestFormatDefaultGitLog(t *testing.T) {
	ts := time.Date(2026, 12, 12, 20, 2, 43, 0, time.FixedZone("CET", 3600)).UnixMilli()
	sess := logline.Session{
		ID:          "ses_1111111",
		ShortID:     "1111111",
		Title:       "Fix parser",
		ProjectName: "alpha",
	}
	msg := logline.Message{
		ID:          "m1",
		SessionID:   "ses_1111111",
		Author:      "you",
		Text:        "first line\n\nsecond line",
		TimeCreated: ts,
	}

	lines := FormatEntry(msg, sess, nil, Options{
		AllProjects: true,
		IsLast:      true,
		Now:         time.UnixMilli(ts).Add(5 * time.Minute),
	})

	wantDate := "Date:   " + time.UnixMilli(ts).Local().Format("Mon Jan 2 15:04:05 2006 -0700")
	want := []string{
		"session ses_1111111 [alpha] (Fix parser)",
		"Author: you",
		wantDate,
		"",
		"    first line",
		"",
		"    second line",
	}
	if len(lines) != len(want) {
		t.Fatalf("expected %d lines, got %d:\n%s", len(want), len(lines), strings.Join(lines, "\n"))
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("line %d: want %q, got %q", i, want[i], lines[i])
		}
	}
}

func TestFormatMultilineWithGraph(t *testing.T) {
	ts := time.Date(2026, 12, 12, 20, 2, 43, 0, time.UTC).UnixMilli()
	sessions := map[string]logline.Session{
		"ses_a":   {ID: "ses_a", ShortID: "a", Title: "Root"},
		"ses_sub": {ID: "ses_sub", ShortID: "sub", Title: "Sub", ParentID: "ses_a"},
	}
	msgs := []logline.Message{
		{ID: "a2", SessionID: "ses_a", Author: "you", Text: "start", TimeCreated: ts},
		{ID: "s1", SessionID: "ses_sub", Author: "you", Text: "subwork", TimeCreated: ts},
		{ID: "a1", SessionID: "ses_a", Author: "you", Text: "init", TimeCreated: ts},
	}
	rows := graph.Build(msgs, sessions)

	lines := FormatEntry(msgs[1], sessions["ses_sub"], &rows[1], Options{
		Graph:  true,
		IsLast: false,
	})
	if lines[0] != "├─● session ses_sub (Sub)" {
		t.Fatalf("unexpected header: %q", lines[0])
	}
	if lines[1] != "│   Author: you" {
		t.Fatalf("unexpected author: %q", lines[1])
	}
	if lines[3] != "│" {
		t.Fatalf("unexpected blank line: %q", lines[3])
	}
	if lines[4] != "│       subwork" {
		t.Fatalf("unexpected body: %q", lines[4])
	}
	if lines[5] != "│" {
		t.Fatalf("unexpected separator: %q", lines[5])
	}

	lastLines := FormatEntry(msgs[2], sessions["ses_a"], &rows[2], Options{
		Graph:  true,
		IsLast: true,
	})
	if lastLines[0] != "● session ses_a (Root)" {
		t.Fatalf("unexpected last header: %q", lastLines[0])
	}
	if lastLines[1] != "  Author: you" {
		t.Fatalf("unexpected last author: %q", lastLines[1])
	}
	if lastLines[3] != "" {
		t.Fatalf("expected empty blank line on last entry, got %q", lastLines[3])
	}
	if lastLines[4] != "      init" {
		t.Fatalf("unexpected last body: %q", lastLines[4])
	}
}

func TestEntryHeightMatchesFormatEntry(t *testing.T) {
	sess := logline.Session{ID: "ses_a", ShortID: "a", Title: "Wrap test"}
	msg := logline.Message{
		ID:          "m1",
		SessionID:   "ses_a",
		Author:      "claude-sonnet-5",
		Text:        "  indented item with several words that wrap cleanly\n\nsuperlongunbrokenidentifier_1234567890_abcdefghijklmnopqrstuvwxyz\nshort",
		TimeCreated: 1797100000000,
	}
	rows := graph.Build([]logline.Message{msg}, map[string]logline.Session{"ses_a": sess})

	for _, tc := range []Options{
		{Width: 40, CursorPrefix: true, IsLast: false},
		{Width: 40, CursorPrefix: true, Graph: true, IsLast: true},
		{Width: 40, Oneline: true, Graph: true, CursorPrefix: true, IsLast: false},
	} {
		lines := FormatEntry(msg, sess, &rows[0], tc)
		h := EntryHeight(msg, &rows[0], tc)
		if h != len(lines) {
			t.Fatalf("opts %+v: EntryHeight=%d != len(FormatEntry)=%d", tc, h, len(lines))
		}
	}
}

func TestFormatOnelineWithoutGraph(t *testing.T) {
	now := time.Now()
	sess := logline.Session{ID: "ses_1111111", ShortID: "1111111", Title: "Fix parser"}
	msg := logline.Message{
		ID:          "m1",
		SessionID:   "ses_1111111",
		Author:      "you",
		Text:        "hello\nworld",
		TimeCreated: now.Add(-5 * time.Minute).UnixMilli(),
	}
	lines := FormatEntry(msg, sess, nil, Options{
		Oneline: true,
		Now:     now,
	})
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}
	if lines[0] != "1111111 (Fix parser) hello world (you, 5m ago)" {
		t.Fatalf("unexpected oneline output: %q", lines[0])
	}
}
