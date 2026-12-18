package opencode

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/shiftgeist/oc-logline/internal/logline"
)

func setupTestDB(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "opencode.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	defer db.Close()

	schema := `
	CREATE TABLE project (
		id text PRIMARY KEY,
		worktree text NOT NULL,
		name text,
		time_created integer NOT NULL,
		time_updated integer NOT NULL,
		sandboxes text NOT NULL DEFAULT '[]'
	);
	CREATE TABLE project_directory (
		project_id text NOT NULL,
		directory text NOT NULL,
		time_created integer NOT NULL,
		PRIMARY KEY (project_id, directory)
	);
	CREATE TABLE session_v2 (
		id text PRIMARY KEY,
		project_id text NOT NULL,
		parent_id text,
		fork_session_id text,
		fork_boundary text,
		slug text NOT NULL,
		directory text NOT NULL,
		title text,
		version text NOT NULL DEFAULT 'v2',
		time_created integer NOT NULL,
		time_updated integer NOT NULL
	);
	CREATE TABLE session_message (
		id text PRIMARY KEY,
		session_id text NOT NULL,
		type text NOT NULL,
		seq integer NOT NULL,
		time_created integer NOT NULL,
		time_updated integer NOT NULL,
		data text NOT NULL
	);
	CREATE TABLE session_part (
		message_id text NOT NULL,
		session_id text NOT NULL,
		ordinal integer NOT NULL,
		type text NOT NULL,
		time_created integer NOT NULL,
		time_updated integer NOT NULL,
		data text NOT NULL,
		PRIMARY KEY (message_id, ordinal)
	);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	seed := `
	INSERT INTO project (id, worktree, name, time_created, time_updated) VALUES
		('global', '/', NULL, 1, 1),
		('proj_a', '/code/alpha', '', 1, 1),
		('proj_b', '/code/beta', 'Beta App', 1, 1);

	INSERT INTO project_directory (project_id, directory, time_created) VALUES
		('proj_a', '/code/alpha', 1),
		('proj_a', '/code/alpha-wt', 1);

	INSERT INTO session_v2 (id, project_id, parent_id, fork_session_id, fork_boundary, slug, directory, title, time_created, time_updated) VALUES
		('ses_a1', 'proj_a', NULL, NULL, NULL, 'alpha-one', '/code/alpha', 'Build alpha', 100, 500),
		('ses_a_sub', 'proj_a', 'ses_a1', NULL, NULL, 'alpha-sub', '/code/alpha', NULL, 200, 300),
		('ses_a_fork', 'proj_a', NULL, 'ses_a1', '{"type":"before","messageID":"m2"}', 'alpha-fork', '/code/alpha-wt', 'Forked alpha', 250, 400),
		('ses_b1', 'proj_b', NULL, NULL, NULL, 'beta-one', '/code/beta', 'Beta work', 150, 600),
		('ses_global', 'global', NULL, NULL, NULL, 'global-one', '/tmp/scratch', 'Scratch', 160, 170);

	INSERT INTO session_message (id, session_id, type, seq, time_created, time_updated, data) VALUES
		('m1', 'ses_a1', 'user', 1, 100, 100, '{"text":"hello alpha"}'),
		('m2', 'ses_a1', 'assistant', 2, 110, 110, '{"model":{"id":"claude-sonnet-5"},"content":[{"type":"tool","name":"bash"}]}'),
		('m3', 'ses_a1', 'assistant', 3, 120, 120, '{"model":{"id":"claude-sonnet-5","variant":"default"},"content":[{"type":"text","text":"inline content reply"}]}'),
		('m4', 'ses_a_sub', 'assistant', 1, 210, 210, '{"model":{"id":"gpt-6.2-sol","variant":"high"},"content":[]}'),
		('m5', 'ses_a_fork', 'user', 1, 260, 260, '{"text":"fork prompt"}'),
		('m6', 'ses_b1', 'user', 1, 600, 600, '{"text":"beta prompt"}'),
		('m7', 'ses_global', 'user', 1, 170, 170, '{"text":"scratch prompt"}');

	INSERT INTO session_part (message_id, session_id, ordinal, type, time_created, time_updated, data) VALUES
		('m4', 'ses_a_sub', 0, 'text', 210, 210, '{"type":"text","text":"part one "}'),
		('m4', 'ses_a_sub', 1, 'text', 211, 211, '{"type":"text","text":"part two"}');
	`
	if _, err := db.Exec(seed); err != nil {
		t.Fatalf("seed db: %v", err)
	}
	return dbPath
}

func TestStoreLoadCurrentProject(t *testing.T) {
	dbPath := setupTestDB(t)
	store := NewStore(dbPath)

	feed, err := store.Load(context.Background(), logline.Query{Dir: "/code/alpha/sub/dir"})
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if feed.ProjectName != "alpha" {
		t.Fatalf("expected project name 'alpha', got %q", feed.ProjectName)
	}

	if len(feed.Messages) != 4 {
		t.Fatalf("expected 4 text messages in proj_a (skipping tool-only m2), got %d", len(feed.Messages))
	}

	if feed.Messages[0].ID != "m5" || feed.Messages[1].ID != "m4" || feed.Messages[2].ID != "m3" || feed.Messages[3].ID != "m1" {
		t.Fatalf("unexpected message order: %+v", feed.Messages)
	}

	if feed.Messages[1].Text != "part one part two" {
		t.Fatalf("expected combined session_part text, got %q", feed.Messages[1].Text)
	}
	if feed.Messages[1].Author != "gpt-6.2-sol#high" || feed.Messages[1].AuthorKind != logline.AuthorAssistant {
		t.Fatalf("unexpected assistant author: %+v", feed.Messages[1])
	}
	if feed.Messages[2].Text != "inline content reply" {
		t.Fatalf("expected inline content text, got %q", feed.Messages[2].Text)
	}
	if feed.Messages[2].Author != "claude-sonnet-5" || feed.Messages[2].AuthorKind != logline.AuthorAssistant {
		t.Fatalf("expected default variant to be omitted from author, got %+v", feed.Messages[2])
	}
	if feed.Messages[3].Author != "you" || feed.Messages[3].AuthorKind != logline.AuthorUser {
		t.Fatalf("unexpected user author: %+v", feed.Messages[3])
	}

	sub := feed.Sessions["ses_a_sub"]
	if sub.Title != "alpha-sub" || sub.ParentID != "ses_a1" {
		t.Fatalf("unexpected subagent session: %+v", sub)
	}

	fork := feed.Sessions["ses_a_fork"]
	if fork.ForkSessionID != "ses_a1" || fork.ForkMessageID != "m2" {
		t.Fatalf("unexpected fork session: %+v", fork)
	}
}

func TestStoreLoadAllProjects(t *testing.T) {
	dbPath := setupTestDB(t)
	store := NewStore(dbPath)

	feed, err := store.Load(context.Background(), logline.Query{Dir: "/code/alpha", AllProjects: true})
	if err != nil {
		t.Fatalf("load all failed: %v", err)
	}

	if len(feed.Messages) != 6 {
		t.Fatalf("expected 6 messages across all projects, got %d", len(feed.Messages))
	}
	if feed.Messages[0].ID != "m6" {
		t.Fatalf("expected newest message m6 first, got %s", feed.Messages[0].ID)
	}
	if feed.Sessions["ses_b1"].ProjectName != "Beta App" {
		t.Fatalf("expected Beta App project name, got %q", feed.Sessions["ses_b1"].ProjectName)
	}
}

func TestStoreLoadGlobalDirectoryExactMatch(t *testing.T) {
	dbPath := setupTestDB(t)
	store := NewStore(dbPath)

	feed, err := store.Load(context.Background(), logline.Query{Dir: "/tmp/scratch"})
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if len(feed.Messages) != 1 || feed.Messages[0].ID != "m7" {
		t.Fatalf("expected global session m7 for exact dir match, got %+v", feed.Messages)
	}
}
