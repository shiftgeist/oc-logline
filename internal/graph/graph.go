package graph

import (
	"hash/fnv"
	"slices"
	"strings"

	"github.com/shiftgeist/oc-logline/internal/logline"
)

type Cell struct {
	Text     string
	ColorIdx int
}

type Row struct {
	Cells            []Cell
	Plain            string
	Width            int
	ContCells        []Cell
	ContPlain        string
	ContTrimmedCells []Cell
	ContTrimmedPlain string
}

func SessionColor(sessionID string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(sessionID))
	return int(h.Sum32())
}

func parentOf(s logline.Session) string {
	if s.ParentID != "" {
		return s.ParentID
	}
	return s.ForkSessionID
}

func Build(messages []logline.Message, sessions map[string]logline.Session) []Row {
	lastIdx := make(map[string]int, len(sessions))
	for i, m := range messages {
		lastIdx[m.SessionID] = i
	}

	var columns []string
	findCol := func(sid string) int {
		return slices.Index(columns, sid)
	}

	rows := make([]Row, len(messages))
	for i, m := range messages {
		parentID := ""
		if sess, ok := sessions[m.SessionID]; ok {
			if p := parentOf(sess); p != "" && p != m.SessionID {
				parentID = p
			}
		}

		col := findCol(m.SessionID)
		inserted := false
		if col == -1 {
			if parentID != "" {
				if pCol := findCol(parentID); pCol >= 0 {
					col = pCol + 1
					columns = slices.Insert(columns, col, m.SessionID)
					inserted = col < len(columns)-1
				}
			}
			if col == -1 {
				columns = append(columns, m.SessionID)
				col = len(columns) - 1
			}
		}

		isLast := i == lastIdx[m.SessionID]
		handoffToParent := false
		parentCol := -1
		if isLast && parentID != "" {
			if pLast, exists := lastIdx[parentID]; exists && pLast > i {
				parentCol = findCol(parentID)
				if parentCol == -1 {
					handoffToParent = true
				}
			}
		}

		closing := isLast && !handoffToParent
		removed := closing && col < len(columns)-1

		glyphs := make([]string, len(columns))
		colors := make([]int, len(columns))
		seps := make([]string, len(columns))
		sepColors := make([]int, len(columns))

		for c, sid := range columns {
			colors[c] = SessionColor(sid)
			switch {
			case c == col:
				glyphs[c] = "●"
			case inserted && !removed && c > col:
				glyphs[c] = `\`
			case removed && !inserted && c > col:
				glyphs[c] = "/"
			default:
				glyphs[c] = "│"
			}
		}

		if closing && parentCol >= 0 {
			lo, hi := col, parentCol
			if lo > hi {
				lo, hi = hi, lo
			}
			connColor := SessionColor(m.SessionID)
			if parentCol > col {
				glyphs[parentCol] = "┤"
			} else {
				glyphs[parentCol] = "├"
			}
			for c := lo; c < hi; c++ {
				seps[c] = "─"
				sepColors[c] = connColor
				if c > lo {
					glyphs[c] = "┼"
				}
			}
		}

		cells := make([]Cell, 0, len(columns)*2)
		var plain strings.Builder
		for c := range columns {
			g := glyphs[c]
			cells = append(cells, Cell{Text: g, ColorIdx: colors[c]})
			plain.WriteString(g)
			if c < len(columns)-1 {
				sep := seps[c]
				if sep == "" {
					sep = " "
				}
				cells = append(cells, Cell{Text: sep, ColorIdx: sepColors[c]})
				plain.WriteString(sep)
			}
		}

		p := plain.String()
		rowW := len([]rune(p))

		if handoffToParent {
			columns[col] = parentID
		} else if closing {
			columns = slices.Delete(columns, col, col+1)
		}

		contTrimmedCells := make([]Cell, 0, len(columns)*2)
		var contTrimmedPlain strings.Builder
		for c, sid := range columns {
			contTrimmedCells = append(contTrimmedCells, Cell{Text: "│", ColorIdx: SessionColor(sid)})
			contTrimmedPlain.WriteString("│")
			if c < len(columns)-1 {
				contTrimmedCells = append(contTrimmedCells, Cell{Text: " ", ColorIdx: 0})
				contTrimmedPlain.WriteByte(' ')
			}
		}

		ctp := contTrimmedPlain.String()
		ctpW := len([]rune(ctp))

		contCells := make([]Cell, len(contTrimmedCells), len(contTrimmedCells)+1)
		copy(contCells, contTrimmedCells)
		cp := ctp
		if ctpW < rowW {
			pad := strings.Repeat(" ", rowW-ctpW)
			contCells = append(contCells, Cell{Text: pad, ColorIdx: 0})
			cp += pad
		}

		rows[i] = Row{
			Cells:            cells,
			Plain:            p,
			Width:            rowW,
			ContCells:        contCells,
			ContPlain:        cp,
			ContTrimmedCells: contTrimmedCells,
			ContTrimmedPlain: ctp,
		}
	}

	return rows
}
