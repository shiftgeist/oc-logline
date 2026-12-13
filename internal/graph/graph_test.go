package graph

import (
	"testing"

	"github.com/shiftgeist/oc-logline/internal/logline"
)

func TestBuildLinearSession(t *testing.T) {
	sessions := map[string]logline.Session{
		"ses_a": {ID: "ses_a", ShortID: "a"},
	}
	msgs := []logline.Message{
		{ID: "m3", SessionID: "ses_a", TimeCreated: 300},
		{ID: "m2", SessionID: "ses_a", TimeCreated: 200},
		{ID: "m1", SessionID: "ses_a", TimeCreated: 100},
	}

	rows := Build(msgs, sessions)
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	for i, row := range rows {
		if row.Plain != "●" {
			t.Fatalf("row %d: expected '●', got %q", i, row.Plain)
		}
	}
}

func TestBuildInterleavedRootSessions(t *testing.T) {
	sessions := map[string]logline.Session{
		"ses_a": {ID: "ses_a", ShortID: "a"},
		"ses_b": {ID: "ses_b", ShortID: "b"},
	}
	msgs := []logline.Message{
		{ID: "a3", SessionID: "ses_a", TimeCreated: 500},
		{ID: "b2", SessionID: "ses_b", TimeCreated: 400},
		{ID: "a2", SessionID: "ses_a", TimeCreated: 300},
		{ID: "b1", SessionID: "ses_b", TimeCreated: 200},
		{ID: "a1", SessionID: "ses_a", TimeCreated: 100},
	}

	rows := Build(msgs, sessions)
	want := []string{
		"●",
		"│ ●",
		"● │",
		"│ ●",
		"●",
	}
	for i, w := range want {
		if rows[i].Plain != w {
			t.Fatalf("row %d: want %q, got %q", i, w, rows[i].Plain)
		}
	}
}

func TestBuildSubagentBranchUnderActiveParent(t *testing.T) {
	sessions := map[string]logline.Session{
		"ses_a":   {ID: "ses_a", ShortID: "a"},
		"ses_sub": {ID: "ses_sub", ShortID: "sub", ParentID: "ses_a"},
	}
	msgs := []logline.Message{
		{ID: "a4", SessionID: "ses_a", TimeCreated: 500},
		{ID: "s2", SessionID: "ses_sub", TimeCreated: 400},
		{ID: "s1", SessionID: "ses_sub", TimeCreated: 300},
		{ID: "a3", SessionID: "ses_a", TimeCreated: 200},
	}

	rows := Build(msgs, sessions)
	want := []string{
		"●",
		"│ ●",
		"├─●",
		"●",
	}
	for i, w := range want {
		if rows[i].Plain != w {
			t.Fatalf("row %d: want %q, got %q", i, w, rows[i].Plain)
		}
	}
}

func TestBuildForkParentOnlyBelow(t *testing.T) {
	sessions := map[string]logline.Session{
		"ses_parent": {ID: "ses_parent", ShortID: "parent"},
		"ses_fork":   {ID: "ses_fork", ShortID: "fork", ForkSessionID: "ses_parent", ForkMessageID: "p2"},
	}
	msgs := []logline.Message{
		{ID: "f2", SessionID: "ses_fork", TimeCreated: 400},
		{ID: "f1", SessionID: "ses_fork", TimeCreated: 300},
		{ID: "p2", SessionID: "ses_parent", TimeCreated: 200},
		{ID: "p1", SessionID: "ses_parent", TimeCreated: 100},
	}

	rows := Build(msgs, sessions)
	want := []string{
		"●",
		"●",
		"●",
		"●",
	}
	for i, w := range want {
		if rows[i].Plain != w {
			t.Fatalf("row %d: want %q, got %q", i, w, rows[i].Plain)
		}
	}
	if rows[0].Cells[0].ColorIdx == rows[2].Cells[0].ColorIdx {
		t.Fatalf("expected fork and parent messages to keep distinct session colors")
	}
}

func TestBuildCompactsInteriorClosedColumn(t *testing.T) {
	sessions := map[string]logline.Session{
		"ses_a": {ID: "ses_a"},
		"ses_b": {ID: "ses_b"},
		"ses_c": {ID: "ses_c"},
	}
	msgs := []logline.Message{
		{ID: "a2", SessionID: "ses_a", TimeCreated: 600},
		{ID: "b2", SessionID: "ses_b", TimeCreated: 500},
		{ID: "c2", SessionID: "ses_c", TimeCreated: 400},
		{ID: "b1", SessionID: "ses_b", TimeCreated: 300},
		{ID: "c1", SessionID: "ses_c", TimeCreated: 200},
		{ID: "a1", SessionID: "ses_a", TimeCreated: 100},
	}

	rows := Build(msgs, sessions)
	want := []string{
		"●",
		"│ ●",
		"│ │ ●",
		"│ ● /",
		"│ ●",
		"●",
	}
	for i, w := range want {
		if rows[i].Plain != w {
			t.Fatalf("row %d: want %q, got %q", i, w, rows[i].Plain)
		}
	}
}

func TestBuildSubagentInsertsAdjacentToParent(t *testing.T) {
	sessions := map[string]logline.Session{
		"ses_a":   {ID: "ses_a"},
		"ses_b":   {ID: "ses_b"},
		"ses_sub": {ID: "ses_sub", ParentID: "ses_a"},
	}
	msgs := []logline.Message{
		{ID: "a2", SessionID: "ses_a", TimeCreated: 700},
		{ID: "b2", SessionID: "ses_b", TimeCreated: 600},
		{ID: "s2", SessionID: "ses_sub", TimeCreated: 500},
		{ID: "s1", SessionID: "ses_sub", TimeCreated: 400},
		{ID: "b1", SessionID: "ses_b", TimeCreated: 300},
		{ID: "a1", SessionID: "ses_a", TimeCreated: 200},
	}

	rows := Build(msgs, sessions)
	want := []string{
		"●",
		"│ ●",
		"│ ● \\",
		"├─● /",
		"│ ●",
		"●",
	}
	for i, w := range want {
		if rows[i].Plain != w {
			t.Fatalf("row %d: want %q, got %q", i, w, rows[i].Plain)
		}
	}
}

func TestBuildContinuationRails(t *testing.T) {
	sessions := map[string]logline.Session{
		"ses_a":   {ID: "ses_a"},
		"ses_sub": {ID: "ses_sub", ParentID: "ses_a"},
	}
	msgs := []logline.Message{
		{ID: "a2", SessionID: "ses_a", TimeCreated: 400},
		{ID: "s1", SessionID: "ses_sub", TimeCreated: 300},
		{ID: "a1", SessionID: "ses_a", TimeCreated: 200},
	}

	rows := Build(msgs, sessions)
	wantCont := []string{"│", "│  ", " "}
	wantTrim := []string{"│", "│", ""}
	for i := range rows {
		if rows[i].ContPlain != wantCont[i] {
			t.Fatalf("row %d ContPlain: want %q, got %q", i, wantCont[i], rows[i].ContPlain)
		}
		if rows[i].ContTrimmedPlain != wantTrim[i] {
			t.Fatalf("row %d ContTrimmedPlain: want %q, got %q", i, wantTrim[i], rows[i].ContTrimmedPlain)
		}
	}
}
