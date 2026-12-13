package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/shiftgeist/oc-logline/internal/graph"
	"github.com/shiftgeist/oc-logline/internal/logline"
	"github.com/shiftgeist/oc-logline/internal/render"
)

type Options struct {
	UserOnly bool
	Oneline  bool
	Graph    bool
}

type loadedMsg struct {
	feed logline.Feed
	err  error
}

type entryBound struct {
	start int
	end   int
}

type Model struct {
	source        logline.Source
	query         logline.Query
	userOnly      bool
	oneline       bool
	graph         bool
	feed          logline.Feed
	filtered      []logline.Message
	graphRows     []graph.Row
	bounds        []entryBound
	totalLines    int
	cursor        int
	lineOffset    int
	width         int
	height        int
	loading       bool
	err           error
	searching     bool
	searchInput   textinput.Model
	searchQuery   string
	ChosenSession *logline.Session
}

var (
	headerStyle = lipgloss.NewStyle().Bold(true)
	pillStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Bold(true)
	dimStyle    = lipgloss.NewStyle().Faint(true)
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
)

func New(source logline.Source, query logline.Query, opts Options) Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "search messages, sessions, authors..."
	ti.CharLimit = 200

	return Model{
		source:      source,
		query:       query,
		userOnly:    opts.UserOnly,
		oneline:     opts.Oneline,
		graph:       opts.Graph,
		loading:     true,
		width:       100,
		height:      24,
		searchInput: ti,
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadCmd()
}

func (m Model) loadCmd() tea.Cmd {
	return func() tea.Msg {
		feed, err := m.source.Load(context.Background(), m.query)
		return loadedMsg{feed: feed, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.width < 20 {
			m.width = 20
		}
		if m.height < 5 {
			m.height = 5
		}
		m.searchInput.SetWidth(max(10, m.width-4))
		m.rebuildLayout()
		m.ensureVisible()
		return m, nil

	case loadedMsg:
		selectedID := m.selectedMsgID()
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			m.feed = msg.feed
			m.applyFilters(selectedID)
		}
		return m, nil

	case tea.KeyPressMsg:
		if m.searching {
			return m.updateSearch(msg)
		}
		return m.updateNav(msg)
	}

	return m, nil
}

func (m Model) selectedMsgID() string {
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return m.filtered[m.cursor].ID
	}
	return ""
}

func (m Model) updateSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searching = false
		m.searchQuery = ""
		m.searchInput.SetValue("")
		m.searchInput.Blur()
		m.applyFilters("")
		return m, nil
	case "enter":
		m.searching = false
		m.searchInput.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	nextQuery := m.searchInput.Value()
	if nextQuery != m.searchQuery {
		m.searchQuery = nextQuery
		m.applyFilters("")
	}
	return m, cmd
}

func (m Model) updateNav(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "j", "down":
		m.moveCursor(1)
	case "k", "up":
		m.moveCursor(-1)
	case "pgdown", "ctrl+d":
		m.movePage(1)
	case "pgup", "ctrl+u":
		m.movePage(-1)
	case "g", "home":
		m.cursor = 0
		m.ensureVisible()
	case "G", "end":
		if len(m.filtered) > 0 {
			m.cursor = len(m.filtered) - 1
			m.ensureVisible()
		}
	case "/":
		m.searching = true
		m.searchInput.SetValue(m.searchQuery)
		m.searchInput.CursorEnd()
		return m, m.searchInput.Focus()
	case "esc":
		if m.searchQuery != "" {
			m.searchQuery = ""
			m.searchInput.SetValue("")
			m.applyFilters("")
		}
	case "o":
		m.oneline = !m.oneline
		m.rebuildLayout()
		m.ensureVisible()
	case "t":
		m.graph = !m.graph
		if m.graph && len(m.graphRows) != len(m.filtered) {
			m.graphRows = graph.Build(m.filtered, m.feed.Sessions)
		}
		m.rebuildLayout()
		m.ensureVisible()
	case "u":
		selectedID := m.selectedMsgID()
		m.userOnly = !m.userOnly
		m.applyFilters(selectedID)
	case "r":
		m.loading = true
		return m, m.loadCmd()
	case "enter":
		if m.cursor >= 0 && m.cursor < len(m.filtered) {
			sid := m.filtered[m.cursor].SessionID
			if sess, ok := m.feed.Sessions[sid]; ok {
				copySess := sess
				m.ChosenSession = &copySess
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m *Model) moveCursor(delta int) {
	if len(m.filtered) == 0 {
		m.cursor = 0
		m.lineOffset = 0
		return
	}
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	m.ensureVisible()
}

func (m *Model) movePage(dir int) {
	if len(m.filtered) == 0 || len(m.bounds) == 0 {
		return
	}
	stepLines := max(1, m.listHeight()/2)
	if m.oneline {
		m.moveCursor(dir * stepLines)
		return
	}
	curStart := m.bounds[m.cursor].start
	if dir > 0 {
		target := curStart + stepLines
		next := m.cursor + 1
		for next < len(m.bounds)-1 && m.bounds[next].start < target {
			next++
		}
		if next >= len(m.filtered) {
			next = len(m.filtered) - 1
		}
		m.cursor = next
	} else {
		target := curStart - stepLines
		prev := m.cursor - 1
		for prev > 0 && m.bounds[prev].start > target {
			prev--
		}
		if prev < 0 {
			prev = 0
		}
		m.cursor = prev
	}
	m.ensureVisible()
}

func (m *Model) applyFilters(preserveMsgID string) {
	needle := strings.ToLower(strings.TrimSpace(m.searchQuery))
	filtered := make([]logline.Message, 0, len(m.feed.Messages))

	for _, msg := range m.feed.Messages {
		if m.userOnly && msg.AuthorKind != logline.AuthorUser {
			continue
		}
		if needle != "" {
			sess := m.feed.Sessions[msg.SessionID]
			if !matchesNeedle(needle, msg, sess) {
				continue
			}
		}
		filtered = append(filtered, msg)
	}

	m.filtered = filtered
	if m.graph {
		m.graphRows = graph.Build(m.filtered, m.feed.Sessions)
	} else {
		m.graphRows = nil
	}

	m.cursor = 0
	if preserveMsgID != "" {
		for i, msg := range m.filtered {
			if msg.ID == preserveMsgID {
				m.cursor = i
				break
			}
		}
	}
	m.rebuildLayout()
	m.lineOffset = 0
	m.ensureVisible()
}

func (m *Model) rebuildLayout() {
	n := len(m.filtered)
	if n == 0 {
		m.bounds = nil
		m.totalLines = 0
		m.lineOffset = 0
		return
	}

	bounds := make([]entryBound, n)
	if m.oneline {
		for i := range n {
			bounds[i] = entryBound{start: i, end: i + 1}
		}
		m.bounds = bounds
		m.totalLines = n
		return
	}

	line := 0
	for i, msg := range m.filtered {
		var gr *graph.Row
		if m.graph && i < len(m.graphRows) {
			gr = &m.graphRows[i]
		}
		h := render.EntryHeight(msg, gr, render.Options{
			Oneline:      false,
			Graph:        m.graph,
			AllProjects:  m.query.AllProjects,
			Width:        m.width,
			CursorPrefix: true,
			IsLast:       i == n-1,
		})
		bounds[i] = entryBound{start: line, end: line + h}
		line += h
	}
	m.bounds = bounds
	m.totalLines = line
}

func matchesNeedle(needle string, msg logline.Message, sess logline.Session) bool {
	return strings.Contains(strings.ToLower(msg.Text), needle) ||
		strings.Contains(strings.ToLower(sess.Title), needle) ||
		strings.Contains(strings.ToLower(sess.ShortID), needle) ||
		strings.Contains(strings.ToLower(sess.ProjectName), needle) ||
		strings.Contains(strings.ToLower(msg.Author), needle)
}

func (m Model) listHeight() int {
	reserved := 2
	if m.searching || m.searchQuery != "" {
		reserved++
	}
	h := m.height - reserved
	if h < 1 {
		return 1
	}
	return h
}

func (m *Model) ensureVisible() {
	h := m.listHeight()
	if len(m.bounds) == 0 || m.cursor < 0 || m.cursor >= len(m.bounds) {
		m.lineOffset = 0
		return
	}
	b := m.bounds[m.cursor]
	entryH := b.end - b.start
	if b.start < m.lineOffset {
		m.lineOffset = b.start
	} else if b.end > m.lineOffset+h {
		if entryH <= h {
			m.lineOffset = b.end - h
		} else {
			m.lineOffset = b.start
		}
	}
	if entryH <= h {
		maxOffset := max(0, m.totalLines-h)
		if m.lineOffset > maxOffset {
			m.lineOffset = maxOffset
		}
	}
	if m.lineOffset < 0 {
		m.lineOffset = 0
	}
}

func (m Model) View() tea.View {
	var b strings.Builder

	b.WriteString(m.renderHeader())
	b.WriteByte('\n')

	if m.searching {
		b.WriteString(m.searchInput.View())
		b.WriteByte('\n')
	} else if m.searchQuery != "" {
		b.WriteString(dimStyle.Render("search: ") + pillStyle.Render(m.searchQuery) + dimStyle.Render(" (esc to clear)"))
		b.WriteByte('\n')
	}

	listH := m.listHeight()
	now := time.Now()

	switch {
	case m.loading && len(m.feed.Messages) == 0:
		b.WriteString(dimStyle.Render("  Loading OpenCode sessions..."))
		b.WriteByte('\n')
		for i := 1; i < listH; i++ {
			b.WriteByte('\n')
		}
	case m.err != nil:
		b.WriteString(errStyle.Render("  Error: " + m.err.Error()))
		b.WriteByte('\n')
		for i := 1; i < listH; i++ {
			b.WriteByte('\n')
		}
	case len(m.filtered) == 0:
		msg := "  No messages found."
		if !m.query.AllProjects && len(m.feed.Messages) == 0 {
			msg = "  No OpenCode messages for this project (try --all)."
		}
		b.WriteString(dimStyle.Render(msg))
		b.WriteByte('\n')
		for i := 1; i < listH; i++ {
			b.WriteByte('\n')
		}
	default:
		viewStart := m.lineOffset
		viewEnd := m.lineOffset + listH
		firstIdx := sort.Search(len(m.bounds), func(i int) bool {
			return m.bounds[i].end > viewStart
		})

		rendered := 0
		for i := firstIdx; i < len(m.filtered) && m.bounds[i].start < viewEnd; i++ {
			msg := m.filtered[i]
			sess := m.feed.Sessions[msg.SessionID]
			var gr *graph.Row
			if m.graph && i < len(m.graphRows) {
				gr = &m.graphRows[i]
			}
			lines := render.FormatEntry(msg, sess, gr, render.Options{
				Oneline:      m.oneline,
				Graph:        m.graph,
				AllProjects:  m.query.AllProjects,
				Color:        true,
				Width:        m.width,
				CursorPrefix: true,
				Selected:     i == m.cursor,
				IsLast:       i == len(m.filtered)-1,
				Now:          now,
			})
			for k, line := range lines {
				lineNum := m.bounds[i].start + k
				if lineNum < viewStart {
					continue
				}
				if lineNum >= viewEnd {
					break
				}
				b.WriteString(line)
				b.WriteByte('\n')
				rendered++
			}
		}
		for i := rendered; i < listH; i++ {
			b.WriteByte('\n')
		}
	}

	b.WriteString(m.renderFooter())

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func (m Model) renderHeader() string {
	scope := "all projects"
	if !m.query.AllProjects {
		if m.feed.ProjectName != "" {
			scope = "project: " + m.feed.ProjectName
		} else {
			scope = "current project"
		}
	}

	parts := []string{
		headerStyle.Render("oc-logline"),
		dimStyle.Render(scope),
	}
	if m.oneline {
		parts = append(parts, pillStyle.Render("[oneline]"))
	}
	if m.graph {
		parts = append(parts, pillStyle.Render("[graph]"))
	}
	if m.userOnly {
		parts = append(parts, pillStyle.Render("[user-only]"))
	}
	if m.loading {
		parts = append(parts, dimStyle.Render("refreshing..."))
	} else {
		parts = append(parts, dimStyle.Render(fmt.Sprintf("%d/%d", len(m.filtered), len(m.feed.Messages))))
	}

	return lipgloss.NewStyle().MaxWidth(m.width).Render(strings.Join(parts, "  "))
}

func (m Model) renderFooter() string {
	hints := "j/k move · / search · o oneline · t graph · u user · r refresh · enter open · q quit"
	if m.searching {
		hints = "type to filter · enter keep · esc clear"
	}
	return dimStyle.MaxWidth(m.width).Render(hints)
}
