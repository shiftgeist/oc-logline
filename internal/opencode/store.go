package opencode

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/shiftgeist/oc-logline/internal/logline"
)

type Store struct {
	dbPath string
}

func NewStore(dbPath string) *Store {
	return &Store{dbPath: dbPath}
}

func DefaultDBPath() (string, error) {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "opencode", "opencode.db"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "opencode", "opencode.db"), nil
}

type projectRow struct {
	id       string
	worktree string
	name     string
}

type messageData struct {
	Text  string `json:"text"`
	Model struct {
		ID      string `json:"id"`
		Variant string `json:"variant"`
	} `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

type partData struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type forkBoundary struct {
	MessageID string `json:"messageID"`
}

func (s *Store) Load(ctx context.Context, q logline.Query) (logline.Feed, error) {
	dsn := fmt.Sprintf("file:%s?mode=ro&_busy_timeout=5000", s.dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return logline.Feed{}, err
	}
	defer db.Close()

	projects, err := loadProjects(ctx, db)
	if err != nil {
		return logline.Feed{}, err
	}

	var matchedProjects []string
	var matchedProjectName string
	var matchDirs []string

	if !q.AllProjects {
		matchDirs = candidateDirs(q.Dir)
		matchedProjects, matchedProjectName, err = findMatchingProjects(ctx, db, projects, matchDirs)
		if err != nil {
			return logline.Feed{}, err
		}
	}

	sessions, sessionList, err := loadSessions(ctx, db, projects, q.AllProjects, matchedProjects, matchDirs)
	if err != nil {
		return logline.Feed{}, err
	}
	if len(sessions) == 0 {
		name := matchedProjectName
		if name == "" && q.Dir != "" {
			name = filepath.Base(filepath.Clean(q.Dir))
		}
		return logline.Feed{
			ProjectName: name,
			Sessions:    sessions,
		}, nil
	}

	if matchedProjectName == "" && !q.AllProjects {
		for _, sess := range sessionList {
			if sess.ProjectName != "" {
				matchedProjectName = sess.ProjectName
				break
			}
		}
		if matchedProjectName == "" && q.Dir != "" {
			matchedProjectName = filepath.Base(filepath.Clean(q.Dir))
		}
	}

	partsByMsg, err := loadTextParts(ctx, db, q.AllProjects, matchedProjects, matchDirs)
	if err != nil {
		return logline.Feed{}, err
	}

	messages, err := loadMessages(ctx, db, sessions, partsByMsg, q.AllProjects, matchedProjects, matchDirs)
	if err != nil {
		return logline.Feed{}, err
	}

	return logline.Feed{
		ProjectName: matchedProjectName,
		Sessions:    sessions,
		Messages:    messages,
	}, nil
}

func loadProjects(ctx context.Context, db *sql.DB) (map[string]projectRow, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, worktree, COALESCE(name, '') FROM project`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make(map[string]projectRow)
	for rows.Next() {
		var p projectRow
		if err := rows.Scan(&p.id, &p.worktree, &p.name); err != nil {
			return nil, err
		}
		projects[p.id] = p
	}
	return projects, rows.Err()
}

func candidateDirs(dir string) []string {
	if dir == "" {
		return nil
	}
	clean := filepath.Clean(dir)
	dirs := []string{clean}
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		resolved = filepath.Clean(resolved)
		if resolved != clean {
			dirs = append(dirs, resolved)
		}
	}
	return dirs
}

func isWithin(dir, root string) bool {
	if root == "" {
		return false
	}
	root = filepath.Clean(root)
	dir = filepath.Clean(dir)
	if dir == root {
		return true
	}
	if root == string(filepath.Separator) {
		return false
	}
	return strings.HasPrefix(dir, root+string(filepath.Separator))
}

func projectDisplayName(p projectRow, fallbackDir string) string {
	if p.name != "" {
		return p.name
	}
	if p.worktree != "" && p.worktree != string(filepath.Separator) {
		return filepath.Base(filepath.Clean(p.worktree))
	}
	if fallbackDir != "" {
		return filepath.Base(filepath.Clean(fallbackDir))
	}
	return p.id
}

func findMatchingProjects(ctx context.Context, db *sql.DB, projects map[string]projectRow, dirs []string) ([]string, string, error) {
	if len(dirs) == 0 {
		return nil, "", nil
	}

	bestLen := -1
	bestID := ""

	for id, p := range projects {
		if id == "global" {
			continue
		}
		for _, d := range dirs {
			if isWithin(d, p.worktree) && len(p.worktree) > bestLen {
				bestLen = len(p.worktree)
				bestID = id
			}
		}
	}

	rows, err := db.QueryContext(ctx, `SELECT project_id, directory FROM project_directory`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var pid, pdir string
			if scanErr := rows.Scan(&pid, &pdir); scanErr != nil {
				return nil, "", scanErr
			}
			if pid == "global" {
				continue
			}
			for _, d := range dirs {
				if isWithin(d, pdir) && len(pdir) > bestLen {
					bestLen = len(pdir)
					bestID = pid
				}
			}
		}
		if err := rows.Err(); err != nil {
			return nil, "", err
		}
	}

	if bestID == "" {
		return nil, "", nil
	}
	return []string{bestID}, projectDisplayName(projects[bestID], dirs[0]), nil
}

func sessionScopeClause(allProjects bool, projectIDs []string, dirs []string) (string, []any) {
	if allProjects {
		return "1=1", nil
	}
	var clauses []string
	var args []any
	if len(projectIDs) > 0 {
		placeholders := make([]string, len(projectIDs))
		for i, id := range projectIDs {
			placeholders[i] = "?"
			args = append(args, id)
		}
		clauses = append(clauses, "s.project_id IN ("+strings.Join(placeholders, ",")+")")
	}
	for _, d := range dirs {
		clauses = append(clauses, "s.directory = ?")
		args = append(args, d)
	}
	if len(clauses) == 0 {
		return "1=0", nil
	}
	return "(" + strings.Join(clauses, " OR ") + ")", args
}

func loadSessions(ctx context.Context, db *sql.DB, projects map[string]projectRow, allProjects bool, projectIDs []string, dirs []string) (map[string]logline.Session, []logline.Session, error) {
	where, args := sessionScopeClause(allProjects, projectIDs, dirs)
	query := `
		SELECT
			s.id,
			s.project_id,
			COALESCE(s.parent_id, ''),
			COALESCE(s.fork_session_id, ''),
			COALESCE(s.fork_boundary, ''),
			s.slug,
			s.directory,
			COALESCE(NULLIF(s.title, ''), s.slug),
			s.time_created,
			s.time_updated
		FROM session_v2 s
		WHERE ` + where

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	sessions := make(map[string]logline.Session)
	var list []logline.Session
	for rows.Next() {
		var sess logline.Session
		var boundaryRaw, slug string
		if err := rows.Scan(
			&sess.ID,
			&sess.ProjectID,
			&sess.ParentID,
			&sess.ForkSessionID,
			&boundaryRaw,
			&slug,
			&sess.Directory,
			&sess.Title,
			&sess.TimeCreated,
			&sess.TimeUpdated,
		); err != nil {
			return nil, nil, err
		}
		sess.ShortID = logline.ShortSessionID(sess.ID)
		if sess.Title == "" {
			sess.Title = slug
		}
		if boundaryRaw != "" {
			var fb forkBoundary
			if json.Unmarshal([]byte(boundaryRaw), &fb) == nil {
				sess.ForkMessageID = fb.MessageID
			}
		}
		if p, ok := projects[sess.ProjectID]; ok {
			sess.ProjectName = projectDisplayName(p, sess.Directory)
		} else {
			sess.ProjectName = filepath.Base(filepath.Clean(sess.Directory))
		}
		sessions[sess.ID] = sess
		list = append(list, sess)
	}
	return sessions, list, rows.Err()
}

func loadTextParts(ctx context.Context, db *sql.DB, allProjects bool, projectIDs []string, dirs []string) (map[string]string, error) {
	where, args := sessionScopeClause(allProjects, projectIDs, dirs)
	query := `
		SELECT p.message_id, p.data
		FROM session_part p
		JOIN session_v2 s ON s.id = p.session_id
		WHERE p.type = 'text' AND ` + where + `
		ORDER BY p.message_id, p.ordinal`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	builders := make(map[string]*strings.Builder)
	for rows.Next() {
		var msgID, raw string
		if err := rows.Scan(&msgID, &raw); err != nil {
			return nil, err
		}
		var pd partData
		if json.Unmarshal([]byte(raw), &pd) != nil || pd.Text == "" {
			continue
		}
		b, ok := builders[msgID]
		if !ok {
			b = &strings.Builder{}
			builders[msgID] = b
		}
		b.WriteString(pd.Text)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make(map[string]string, len(builders))
	for k, b := range builders {
		out[k] = b.String()
	}
	return out, nil
}

func loadMessages(ctx context.Context, db *sql.DB, sessions map[string]logline.Session, partsByMsg map[string]string, allProjects bool, projectIDs []string, dirs []string) ([]logline.Message, error) {
	where, args := sessionScopeClause(allProjects, projectIDs, dirs)
	query := `
		SELECT m.id, m.session_id, m.type, m.seq, m.time_created, m.data
		FROM session_message m
		JOIN session_v2 s ON s.id = m.session_id
		WHERE m.type IN ('user', 'assistant') AND ` + where + `
		ORDER BY m.time_created DESC, m.seq DESC`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []logline.Message
	for rows.Next() {
		var m logline.Message
		var msgType, raw string
		if err := rows.Scan(&m.ID, &m.SessionID, &msgType, &m.Seq, &m.TimeCreated, &raw); err != nil {
			return nil, err
		}
		if _, ok := sessions[m.SessionID]; !ok {
			continue
		}

		var md messageData
		if json.Unmarshal([]byte(raw), &md) != nil {
			continue
		}

		switch msgType {
		case "user":
			if strings.TrimSpace(md.Text) == "" {
				continue
			}
			m.AuthorKind = logline.AuthorUser
			m.Author = "you"
			m.Text = md.Text
		case "assistant":
			text := partsByMsg[m.ID]
			if text == "" && len(md.Content) > 0 {
				var b strings.Builder
				for _, c := range md.Content {
					if c.Type == "text" && c.Text != "" {
						b.WriteString(c.Text)
					}
				}
				text = b.String()
			}
			if strings.TrimSpace(text) == "" {
				continue
			}
			m.AuthorKind = logline.AuthorAssistant
			m.Author = md.Model.ID
			if m.Author == "" {
				m.Author = "assistant"
			} else if v := strings.TrimSpace(md.Model.Variant); v != "" && v != "default" {
				m.Author += "#" + v
			}
			m.Text = text
		default:
			continue
		}

		messages = append(messages, m)
	}
	return messages, rows.Err()
}
