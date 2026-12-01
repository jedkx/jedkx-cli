package ui

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/jedkx/jedkx-cli/internal/catalog"
	"github.com/jedkx/jedkx-cli/internal/launch"
	"github.com/jedkx/jedkx-cli/internal/source"
)

type messageReader struct {
	request      *catalog.Item
	turns        []source.Turn
	turn, offset int
	loading      bool
	err          error
	message      string
}

type readerLoadedMsg struct {
	request *catalog.Item
	turns   []source.Turn
	err     error
}

type readerCopiedMsg struct {
	request *catalog.Item
	err     error
}

func (m Model) openReader() (tea.Model, tea.Cmd) {
	item, ok := m.selected()
	if !ok {
		m.say("select a chat to read its messages", false)
		return m, nil
	}
	tr, ok := catalog.Adapter(item.Tool).(source.Transcriber)
	if !ok {
		m.say("reading messages is not supported for "+item.Tool, true)
		return m, nil
	}
	m.reader = messageReader{request: &item, loading: true}
	return m, func() tea.Msg {
		turns, err := tr.Transcript(item.Session)
		return readerLoadedMsg{&item, turns, err}
	}
}

func (m Model) updateReader(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	r := &m.reader
	key := k.String()
	switch key {
	case "esc", "i", "q":
		*r = messageReader{}
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	}
	if len(r.turns) == 0 || r.err != nil {
		return m, nil
	}
	switch key {
	case "left", "right":
		next := r.turn + 1
		if key == "left" {
			next = r.turn - 1
		}
		next = max(0, min(next, len(r.turns)-1))
		if next != r.turn {
			r.turn, r.offset, r.message = next, 0, ""
		}
	case "up", "down", "pgup", "pgdown", "home", "end":
		limit := max(0, len(m.readerLines())-m.readerHeight())
		offset := min(r.offset, limit)
		switch key {
		case "up":
			offset--
		case "down":
			offset++
		case "pgup":
			offset -= m.readerHeight()
		case "pgdown":
			offset += m.readerHeight()
		case "home":
			offset = 0
		case "end":
			offset = limit
		}
		r.offset = max(0, min(offset, limit))
	case "c":
		request, text := r.request, r.turns[r.turn].Text
		r.message = "Copying…"
		return m, func() tea.Msg { return readerCopiedMsg{request, launch.Copy(text)} }
	}
	return m, nil
}

func (m Model) readerHeight() int { return max(1, m.h-5) }

var readerFence = regexp.MustCompile(`^ {0,3}(\x60{3,}|~{3,})(.*)$`)

func (m Model) readerLines() []string {
	text := ansi.Strip(m.reader.turns[m.reader.turn].Text)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\t", "    ")
	text = strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	width := max(1, m.w-2)
	var lines []string
	var fence string
	for line := range strings.SplitSeq(text, "\n") {
		trim := strings.TrimSpace(line)
		marker := readerFence.FindStringSubmatch(line)
		st := m.styles.sText
		wrapped := ansi.Wrap(line, width, "")
		switch {
		case fence != "":
			st, wrapped = m.styles.sTitle, ansi.Hardwrap(line, width, true)
			if len(marker) > 0 && marker[1][0] == fence[0] &&
				len(marker[1]) >= len(fence) && strings.TrimSpace(marker[2]) == "" {
				st, fence = m.styles.sDim, ""
			}
		case len(marker) > 0 && (marker[1][0] == '~' || !strings.ContainsRune(marker[2], '`')):
			st, fence = m.styles.sDim, marker[1]
		case strings.HasPrefix(trim, "#"):
			st = m.styles.sBold
		}
		for part := range strings.SplitSeq(wrapped, "\n") {
			lines = append(lines, " "+st.Render(part))
		}
	}
	return lines
}

func (m Model) readerView() string {
	r := m.reader
	lines := []string{" " + m.styles.sBold.Render(r.request.Label())}
	hints := m.keys("esc", "back")
	switch {
	case r.loading:
		lines = append(lines, " Loading messages…")
	case r.err != nil:
		lines = append(lines, " "+m.accent().Render(r.err.Error()))
	case len(r.turns) == 0:
		lines = append(lines, " No text messages")
	default:
		who := "Claude"
		if r.request.Tool == "codex" {
			who = "Codex"
		}
		if r.turns[r.turn].User {
			who = "You"
		}
		body := m.readerLines()
		start := min(r.offset, max(0, len(body)-m.readerHeight()))
		end := min(start+m.readerHeight(), len(body))
		lines = append(lines, " "+m.accent().Bold(true).Render(who)+m.styles.sDim.Render(fmt.Sprintf(" · message %d / %d · lines %d–%d / %d", r.turn+1, len(r.turns), start+1, end, len(body))))
		lines = append(lines, body[start:end]...)
		hints = m.keys("c", "copy", "esc", "back", "← →", "message", "↑ ↓", "scroll")
	}
	if r.message != "" {
		lines = append(lines, " "+m.styles.sMuted.Render(r.message))
	}
	lines = append(lines, " "+hints)
	return m.fitScreen(lines)
}
