package logline

import "context"

type AuthorKind int

const (
	AuthorUser AuthorKind = iota
	AuthorAssistant
)

type Session struct {
	ID            string
	ShortID       string
	Title         string
	ProjectID     string
	ProjectName   string
	Directory     string
	ParentID      string
	ForkSessionID string
	ForkMessageID string
	TimeCreated   int64
	TimeUpdated   int64
}

type Message struct {
	ID          string
	SessionID   string
	Seq         int
	AuthorKind  AuthorKind
	Author      string
	Text        string
	TimeCreated int64
}

type Query struct {
	Dir         string
	AllProjects bool
}

type Feed struct {
	ProjectName string
	Sessions    map[string]Session
	Messages    []Message
}

type Source interface {
	Load(ctx context.Context, q Query) (Feed, error)
}

func ShortSessionID(id string) string {
	trimmed := id
	if len(trimmed) > 4 && trimmed[:4] == "ses_" {
		trimmed = trimmed[4:]
	}
	if len(trimmed) > 7 {
		return trimmed[:7]
	}
	return trimmed
}
