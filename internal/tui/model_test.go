package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/shiftgeist/oc-logline/internal/logline"
)

type stubSource struct {
	feed  logline.Feed
	err   error
	loads int
}

func (s *stubSource) Load(_ context.Context, _ logline.Query) (logline.Feed, error) {
	s.loads++
	return s.feed, s.err
}

func testFeed() logline.Feed {
	now := time.Now().UnixMilli()
	return logline.Feed{
		ProjectName: "alpha",
		Sessions: map[string]logline.Session{
			"ses_1111111": {
				ID:          "ses_1111111",
				ShortID:     "1111111",
				Title:       "Fix parser",
				ProjectName: "alpha",
				Directory:   "/code/alpha",
			},
			"ses_2222222": {
				ID:          "ses_2222222",
				ShortID:     "2222222",
				Title:       "Subagent check",
				ProjectName: "beta",
				Directory:   "/code/beta",
				ParentID:    "ses_1111111",
			},
		},
		Messages: []logline.Message{
			{
				ID:          "m3",
				SessionID:   "ses_1111111",
				AuthorKind:  logline.AuthorAssistant,
				Author:      "claude-sonnet-5",
				Text:        "Done fixing\n\n   the parser.",
				TimeCreated: now - int64(5*time.Minute/time.Millisecond),
			},
			{
				ID:          "m2",
				SessionID:   "ses_2222222",
				AuthorKind:  logline.AuthorUser,
				Author:      "you",
				Text:        "Check edge case",
				TimeCreated: now - int64(2*time.Hour/time.Millisecond),
			},
			{
				ID:          "m1",
				SessionID:   "ses_1111111",
				AuthorKind:  logline.AuthorUser,
				Author:      "you",
				Text:        "Start debugging",
				TimeCreated: now - int64(48*time.Hour/time.Millisecond),
			},
		},
	}
}

func TestModelFilterUserOnlyAndToggle(t *testing.T) {
	src := &stubSource{feed: testFeed()}
	m := New(src, logline.Query{Dir: "/code/alpha"}, Options{UserOnly: true})
	updated, _ := m.Update(loadedMsg{feed: src.feed})
	m = updated.(Model)

	if len(m.filtered) != 2 {
		t.Fatalf("expected 2 user messages, got %d", len(m.filtered))
	}

	updated, _ = m.Update(tea.KeyPressMsg{Code: 'u', Text: "u"})
	m = updated.(Model)
	if len(m.filtered) != 3 {
		t.Fatalf("expected 3 messages after toggling user-only off, got %d", len(m.filtered))
	}
}

func TestModelSearchAndEnterHandover(t *testing.T) {
	src := &stubSource{feed: testFeed()}
	m := New(src, logline.Query{Dir: "/code/alpha"}, Options{})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = updated.(Model)
	updated, _ = m.Update(loadedMsg{feed: src.feed})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m = updated.(Model)
	for _, r := range "edge" {
		updated, _ = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = updated.(Model)
	}
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(Model)

	if len(m.filtered) != 1 || m.filtered[0].ID != "m2" {
		t.Fatalf("expected search to match only m2, got %+v", m.filtered)
	}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(Model)
	if cmd == nil {
		t.Fatalf("expected quit cmd on Enter handover")
	}
	if m.ChosenSession == nil || m.ChosenSession.ID != "ses_2222222" {
		t.Fatalf("expected ChosenSession ses_2222222, got %+v", m.ChosenSession)
	}
}

func TestModelRefreshPreservesSelection(t *testing.T) {
	src := &stubSource{feed: testFeed()}
	m := New(src, logline.Query{Dir: "/code/alpha"}, Options{})
	updated, _ := m.Update(loadedMsg{feed: src.feed})
	m = updated.(Model)

	updated, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = updated.(Model)
	if m.filtered[m.cursor].ID != "m2" {
		t.Fatalf("expected cursor on m2, got %s", m.filtered[m.cursor].ID)
	}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	m = updated.(Model)
	if cmd == nil {
		t.Fatalf("expected refresh cmd")
	}
	msg := cmd()
	updated, _ = m.Update(msg)
	m = updated.(Model)

	if src.loads != 1 {
		t.Fatalf("expected 1 reload call, got %d", src.loads)
	}
	if m.filtered[m.cursor].ID != "m2" {
		t.Fatalf("expected cursor preserved on m2, got %s", m.filtered[m.cursor].ID)
	}
}

func TestRenderDefaultGitLogAndToggles(t *testing.T) {
	src := &stubSource{feed: testFeed()}
	m := New(src, logline.Query{AllProjects: true}, Options{})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 30})
	m = updated.(Model)
	updated, _ = m.Update(loadedMsg{feed: src.feed})
	m = updated.(Model)

	view := m.View().Content
	for _, want := range []string{"session ses_1111111", "[alpha]", "(Fix parser)", "Author: claude-sonnet-5", "Date:", "Done fixing"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected default git log view to contain %q, got:\n%s", want, view)
		}
	}

	updated, _ = m.Update(tea.KeyPressMsg{Code: 't', Text: "t"})
	m = updated.(Model)
	if !m.graph {
		t.Fatalf("expected graph enabled after 't'")
	}
	view = m.View().Content
	if !strings.Contains(view, "●") || !strings.Contains(view, "├") {
		t.Fatalf("expected graph rails in multi-line view, got:\n%s", view)
	}

	updated, _ = m.Update(tea.KeyPressMsg{Code: 'o', Text: "o"})
	m = updated.(Model)
	if !m.oneline {
		t.Fatalf("expected oneline enabled after 'o'")
	}
	view = m.View().Content
	for _, want := range []string{"1111111", "[alpha]", "(Fix parser)", "Done fixing the parser.", "(claude-sonnet-5,"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected oneline view to contain %q, got:\n%s", want, view)
		}
	}
}

func TestRenderOnelineGraphOption(t *testing.T) {
	src := &stubSource{feed: testFeed()}
	m := New(src, logline.Query{AllProjects: true}, Options{Oneline: true, Graph: true})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 20})
	m = updated.(Model)
	updated, _ = m.Update(loadedMsg{feed: src.feed})
	m = updated.(Model)

	view := m.View().Content
	for _, want := range []string{"1111111", "[alpha]", "(Fix parser)", "Done fixing the parser.", "(claude-sonnet-5,"} {
		if !strings.Contains(view, want) {
			t.Fatalf("expected view to contain %q, got:\n%s", want, view)
		}
	}
}
