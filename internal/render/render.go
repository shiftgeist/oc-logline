package render

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"

	"github.com/shiftgeist/oc-logline/internal/graph"
	"github.com/shiftgeist/oc-logline/internal/logline"
)

type Options struct {
	Oneline      bool
	Graph        bool
	AllProjects  bool
	Color        bool
	Width        int
	CursorPrefix bool
	Selected     bool
	IsLast       bool
	Now          time.Time
}

var (
	RailColors = []lipgloss.Style{
		lipgloss.NewStyle().Foreground(lipgloss.Color("6")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("2")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("4")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("5")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("14")),
		lipgloss.NewStyle().Foreground(lipgloss.Color("10")),
	}
	dimStyle      = lipgloss.NewStyle().Faint(true)
	hashStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	projectStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))
	titleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	cursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)
	selectedStyle = lipgloss.NewStyle().Bold(true)
)

func EntryHeight(msg logline.Message, gr *graph.Row, opts Options) int {
	if opts.Oneline {
		return 1
	}
	prefixW := 0
	if opts.CursorPrefix {
		prefixW += 2
	}
	if opts.Graph && gr != nil {
		prefixW += gr.Width + 1
	}
	bodyW := 0
	if opts.Width > 0 {
		bodyW = max(12, opts.Width-prefixW-4)
	}
	bodyLines := formatBodyLines(msg.Text, bodyW)
	h := 4 + len(bodyLines)
	if !opts.IsLast {
		h++
	}
	return h
}

func FormatEntry(msg logline.Message, sess logline.Session, gr *graph.Row, opts Options) []string {
	if opts.Oneline {
		return []string{formatOneline(msg, sess, gr, opts)}
	}
	return formatMultiline(msg, sess, gr, opts)
}

func formatOneline(msg logline.Message, sess logline.Session, gr *graph.Row, opts Options) string {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}

	prefix := ""
	prefixW := 0
	if opts.CursorPrefix {
		prefixW = 2
		if opts.Selected {
			if opts.Color {
				prefix = cursorStyle.Render("▸ ")
			} else {
				prefix = "▸ "
			}
		} else {
			prefix = "  "
		}
	}

	graphStr := ""
	graphW := 0
	if opts.Graph && gr != nil {
		graphStr = renderCells(gr.Cells, opts.Color) + " "
		graphW = gr.Width + 1
	}

	shortID := sess.ShortID
	if shortID == "" {
		shortID = logline.ShortSessionID(msg.SessionID)
	}

	projBadge := ""
	projBadgeW := 0
	if opts.AllProjects && sess.ProjectName != "" {
		pName := sess.ProjectName
		if opts.Width > 0 {
			pName = TruncateText(pName, 18)
		}
		projBadge = "[" + pName + "] "
		projBadgeW = runewidth.StringWidth(projBadge)
	}

	title := CollapseWhitespace(sess.Title)
	if opts.Width > 0 {
		title = TruncateText(title, 28)
	}
	titleBadge := ""
	titleBadgeW := 0
	if title != "" {
		titleBadge = "(" + title + ") "
		titleBadgeW = runewidth.StringWidth(titleBadge)
	}

	relTime := FormatRelativeTime(msg.TimeCreated, now)
	metaSuffix := fmt.Sprintf("(%s, %s)", msg.Author, relTime)

	excerpt := CollapseWhitespace(msg.Text)
	if opts.Width > 0 {
		fixedW := prefixW + graphW + runewidth.StringWidth(shortID) + 1 + projBadgeW + titleBadgeW + 1 + runewidth.StringWidth(metaSuffix)
		availExcerpt := max(8, opts.Width-fixedW)
		excerpt = TruncateText(excerpt, availExcerpt)
	}

	idPart := shortID
	projPart := projBadge
	titlePart := titleBadge
	excerptPart := excerpt
	metaPart := metaSuffix

	if opts.Color {
		idPart = hashStyle.Render(shortID)
		if projBadge != "" {
			projPart = projectStyle.Render(projBadge)
		}
		if titleBadge != "" {
			titlePart = titleStyle.Render(titleBadge)
		}
		if opts.Selected {
			excerptPart = selectedStyle.Render(excerpt)
		}
		metaPart = dimStyle.Render(metaSuffix)
	}

	line := fmt.Sprintf("%s%s%s %s%s%s %s", prefix, graphStr, idPart, projPart, titlePart, excerptPart, metaPart)
	return clampLine(line, opts.Width, opts.Color)
}

func formatMultiline(msg logline.Message, sess logline.Session, gr *graph.Row, opts Options) []string {
	cursorHead := ""
	cursorCont := ""
	prefixW := 0
	if opts.CursorPrefix {
		prefixW += 2
		cursorCont = "  "
		if opts.Selected {
			if opts.Color {
				cursorHead = cursorStyle.Render("▸ ")
			} else {
				cursorHead = "▸ "
			}
		} else {
			cursorHead = "  "
		}
	}

	graphHead := ""
	graphCont := ""
	graphContTrim := ""
	if opts.Graph && gr != nil {
		graphHead = renderCells(gr.Cells, opts.Color) + " "
		graphCont = renderCells(gr.ContCells, opts.Color) + " "
		graphContTrim = renderCells(gr.ContTrimmedCells, opts.Color)
		prefixW += gr.Width + 1
	}

	sid := sess.ID
	if sid == "" {
		sid = msg.SessionID
	}

	projBadge := ""
	if opts.AllProjects && sess.ProjectName != "" {
		projBadge = " [" + sess.ProjectName + "]"
	}

	title := CollapseWhitespace(sess.Title)
	titleBadge := ""
	if title != "" {
		titleBadge = " (" + title + ")"
	}

	sessionHead := "session " + sid
	if opts.Color {
		if opts.Selected {
			sessionHead = hashStyle.Bold(true).Render(sessionHead)
		} else {
			sessionHead = hashStyle.Render(sessionHead)
		}
		if projBadge != "" {
			projBadge = projectStyle.Render(projBadge)
		}
		if titleBadge != "" {
			titleBadge = titleStyle.Render(titleBadge)
		}
	}

	dateStr := "unknown"
	if msg.TimeCreated > 0 {
		dateStr = time.UnixMilli(msg.TimeCreated).Local().Format("Mon Jan 2 15:04:05 2006 -0700")
	}

	authorLine := "Author: " + msg.Author
	dateLine := "Date:   " + dateStr
	if opts.Color {
		authorLine = dimStyle.Render(authorLine)
		dateLine = dimStyle.Render(dateLine)
	}

	bodyW := 0
	if opts.Width > 0 {
		bodyW = max(12, opts.Width-prefixW-4)
	}
	bodyLines := formatBodyLines(msg.Text, bodyW)

	blankLine := cursorCont + graphContTrim
	if !opts.CursorPrefix && graphContTrim == "" {
		blankLine = ""
	}

	lines := make([]string, 0, 5+len(bodyLines))
	lines = append(lines, clampLine(cursorHead+graphHead+sessionHead+projBadge+titleBadge, opts.Width, opts.Color))
	lines = append(lines, clampLine(cursorCont+graphCont+authorLine, opts.Width, opts.Color))
	lines = append(lines, clampLine(cursorCont+graphCont+dateLine, opts.Width, opts.Color))
	lines = append(lines, clampLine(blankLine, opts.Width, opts.Color))

	for _, bl := range bodyLines {
		if bl == "" {
			lines = append(lines, clampLine(blankLine, opts.Width, opts.Color))
			continue
		}
		text := "    " + bl
		if opts.Color && opts.Selected {
			text = selectedStyle.Render(text)
		}
		lines = append(lines, clampLine(cursorCont+graphCont+text, opts.Width, opts.Color))
	}

	if !opts.IsLast {
		lines = append(lines, clampLine(blankLine, opts.Width, opts.Color))
	}
	return lines
}

func clampLine(line string, width int, color bool) string {
	if width <= 0 {
		return line
	}
	if color {
		return lipgloss.NewStyle().MaxWidth(width).Render(line)
	}
	return TruncateText(line, width)
}

func renderCells(cells []graph.Cell, color bool) string {
	if len(cells) == 0 {
		return ""
	}
	var b strings.Builder
	for _, cell := range cells {
		if !color || strings.TrimSpace(cell.Text) == "" {
			b.WriteString(cell.Text)
			continue
		}
		style := RailColors[absInt(cell.ColorIdx)%len(RailColors)]
		b.WriteString(style.Render(cell.Text))
	}
	return b.String()
}

func formatBodyLines(text string, maxW int) []string {
	norm := strings.ReplaceAll(text, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	raw := strings.Split(norm, "\n")

	start := 0
	for start < len(raw) && strings.TrimSpace(raw[start]) == "" {
		start++
	}
	end := len(raw)
	for end > start && strings.TrimSpace(raw[end-1]) == "" {
		end--
	}
	if start >= end {
		return []string{""}
	}

	out := make([]string, 0, end-start)
	for _, line := range raw[start:end] {
		line = strings.ReplaceAll(line, "\t", "    ")
		line = strings.TrimRightFunc(line, unicode.IsSpace)
		if line == "" {
			out = append(out, "")
			continue
		}
		if maxW <= 0 || runewidth.StringWidth(line) <= maxW {
			out = append(out, line)
			continue
		}
		out = append(out, wrapLine(line, maxW)...)
	}
	return out
}

func wrapLine(line string, maxW int) []string {
	if maxW <= 0 || runewidth.StringWidth(line) <= maxW {
		return []string{line}
	}

	leadSpaces := len(line) - len(strings.TrimLeft(line, " "))
	indent := ""
	if leadSpaces > 0 && leadSpaces < maxW/2 {
		indent = line[:leadSpaces]
	}

	var out []string
	var cur strings.Builder
	curW := 0

	words := strings.Fields(line)
	if len(words) == 0 {
		return []string{""}
	}

	startLine := func() {
		if indent != "" {
			cur.WriteString(indent)
			curW = len(indent)
		}
	}

	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
			curW = 0
		}
	}

	availW := max(1, maxW-len(indent))
	startLine()
	for _, w := range words {
		ww := runewidth.StringWidth(w)
		if curW == len(indent) {
			if curW+ww <= maxW {
				cur.WriteString(w)
				curW += ww
				continue
			}
			for _, chunk := range splitLongWord(w, availW) {
				out = append(out, indent+chunk)
			}
			continue
		}
		if curW+1+ww <= maxW {
			cur.WriteByte(' ')
			cur.WriteString(w)
			curW += 1 + ww
			continue
		}
		flush()
		startLine()
		if curW+ww <= maxW {
			cur.WriteString(w)
			curW += ww
		} else {
			for _, chunk := range splitLongWord(w, availW) {
				out = append(out, indent+chunk)
			}
			cur.Reset()
			curW = 0
			startLine()
		}
	}
	if curW > len(indent) {
		flush()
	}
	return out
}

func splitLongWord(w string, maxW int) []string {
	if maxW <= 0 {
		return []string{w}
	}
	var out []string
	var cur strings.Builder
	curW := 0
	for _, r := range w {
		rw := runewidth.RuneWidth(r)
		if rw <= 0 {
			rw = 1
		}
		if curW > 0 && curW+rw > maxW {
			out = append(out, cur.String())
			cur.Reset()
			curW = 0
		}
		cur.WriteRune(r)
		curW += rw
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func CollapseWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func TruncateText(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= maxW {
		return s
	}
	if maxW == 1 {
		return "…"
	}
	return runewidth.Truncate(s, maxW, "…")
}

func FormatRelativeTime(unixMs int64, now time.Time) string {
	if unixMs <= 0 {
		return "unknown"
	}
	d := now.Sub(time.UnixMilli(unixMs))
	if d < time.Minute {
		if d < 5*time.Second {
			return "now"
		}
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	days := int(d.Hours() / 24)
	if days < 30 {
		return fmt.Sprintf("%dd ago", days)
	}
	months := days / 30
	if months < 12 {
		return fmt.Sprintf("%dmo ago", months)
	}
	return fmt.Sprintf("%dy ago", days/365)
}
