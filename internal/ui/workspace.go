package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const previewMinWidth = 100

type workspaceMotionTick uint64

type workspaceMotion struct {
	revision uint64
	step     int
	from     int
	to       int
	reveal   bool
	moving   bool
}

func (m Model) previewVisible() bool {
	if m.w >= previewMinWidth && m.h >= 18 {
		return !m.previewHidden
	}
	return m.previewOn
}

func (m Model) sidePreview() bool {
	return m.w >= previewMinWidth && m.h >= 18 && m.previewVisible()
}

func (m Model) listWidth() int {
	if !m.sidePreview() {
		return m.w
	}
	width := m.previewColumns
	if width == 0 {
		width = min(54, m.w*2/5)
	}
	return m.w - max(28, min(width, m.w-46)) - 1
}

func (m Model) listTop() int {
	return m.headerRows() + 2 + m.liveRows()
}

func (m Model) workspace() string {
	left := m
	left.w = m.listWidth()
	list := left.list(m.listRows())
	if !m.sidePreview() {
		return list + m.detail()
	}
	rows := strings.Split(strings.TrimSuffix(list, "\n"), "\n")
	width := m.w - left.w - 1
	panel := m.previewPanel(width, len(rows))
	rule := m.styles.sRule
	if m.previewDrag {
		rule = m.accent()
	}
	for i, line := range rows {
		part := ansi.Truncate(panel[i], width, "")
		if m.workspaceMotion.reveal && m.workspaceMotion.moving {
			shift := width * (drawerSteps - m.workspaceMotion.step) / (drawerSteps * 3)
			part = strings.Repeat(" ", shift) + ansi.Truncate(part, width-shift, "")
		}
		rows[i] = padRight(ansi.Truncate(line, left.w, ""), left.w) + rule.Render("│") + part
	}
	return strings.Join(rows, "\n") + "\n"
}

func (m Model) previewPanel(width, height int) []string {
	lines := make([]string, height)
	it, ok := m.selected()
	if !ok {
		panel := m
		panel.w = width
		if info := panel.folderInfo(); len(info) > 0 {
			copy(lines, info)
		} else {
			lines[0] = m.styles.sDim.Render(" Select a chat")
		}
		return lines
	}
	lines[0] = " " + m.styles.sBold.Render(ansi.Truncate(it.Label(), width-2, "…"))
	if height > 1 {
		status := m.styles.sMuted.Render(it.Tool)
		if live, ok := m.liveChats[it.Key()]; ok {
			status += "  " + m.liveBadge(live.state, true)
			if live.tool != "" {
				status += m.styles.sDim.Render(" · " + live.tool)
			}
		}
		lines[1] = " " + status
	}
	if height > 2 {
		lines[2] = " " + m.styles.sRule.Render(strings.Repeat("─", max(0, width-2)))
	}
	if height > 3 {
		m.writePreview(lines[3:], width, 1)
	}
	return lines
}

func (m Model) writePreview(lines []string, width, left int) {
	room := len(lines)
	if room <= 0 {
		return
	}
	prefix := strings.Repeat(" ", left)
	turns := m.preview
	if len(turns) == 0 {
		label := "No messages to show"
		if m.previewLoading {
			label = "Loading preview…"
		}
		lines[0] = prefix + m.styles.sDim.Render(label)
		return
	}
	end := len(turns) - min(m.previewScroll, max(0, len(turns)-room))
	start := max(0, end-room)
	for i, turn := range turns[start:end] {
		who, style := m.accent().Render("You › "), m.styles.sTitle
		if !turn.User {
			who, style = m.styles.sNeon.Render("AI  ‹ "), m.styles.sMuted
		}
		lines[i] = prefix + who + style.Render(ansi.Truncate(turn.Text, max(1, width-left-7), "…"))
	}
}

func (m Model) selectionBar(row int, selected bool) string {
	a := m.workspaceMotion
	if a.moving && a.from != a.to {
		at := (a.from*(drawerSteps-a.step) + a.to*a.step + drawerSteps/2) / drawerSteps
		if row == at {
			return m.accent().Bold(true).Render("▌ ")
		}
		return "  "
	}
	if selected {
		return m.accent().Bold(true).Render("▌ ")
	}
	return "  "
}

func (m *Model) animateWorkspace(old Model, msg tea.Msg) tea.Cmd {
	a := &m.workspaceMotion
	if !m.cfg.Animation || !m.mouseWorkspace() || m.menu {
		a.moving = false
		return nil
	}
	if m.cursor != old.cursor || m.previewVisible() != old.previewVisible() {
		a.revision++
		a.step = 1
		a.from, a.to = old.cursor, m.cursor
		if a.from < m.offset || a.from >= m.offset+m.listRows() || old.offset != m.offset {
			a.from = a.to
		}
		a.reveal = m.previewVisible() && (m.previewVisible() != old.previewVisible() || m.selectedKey() != old.selectedKey())
		a.moving = a.from != a.to || a.reveal
		if a.moving {
			return workspaceFrame(a.revision)
		}
	}
	if tick, ok := msg.(workspaceMotionTick); ok && uint64(tick) == a.revision && a.moving {
		a.step++
		a.moving = a.step < drawerSteps
		if a.moving {
			return workspaceFrame(a.revision)
		}
	}
	return nil
}

func workspaceFrame(revision uint64) tea.Cmd {
	return tea.Tick(22*time.Millisecond, func(time.Time) tea.Msg { return workspaceMotionTick(revision) })
}

type liveFilterChip struct {
	from, to int
	state    liveState
}

func (m Model) liveChips(counts [5]int) (string, []liveFilterChip) {
	line := " " + m.accent().Bold(true).Render("◉") + " " + m.styles.sBold.Render("Live")
	if m.w < 28 || (m.w < 52 && counts[liveBusy]*counts[liveWaiting]*counts[liveReady] > 0) {
		line = " " + m.styles.sBold.Render("Live")
	}
	var chips []liveFilterChip
	for _, state := range []liveState{liveBusy, liveWaiting, liveReady} {
		if counts[state] == 0 && (!m.liveFiltered || m.liveFilter != state) {
			continue
		}
		chip := m.liveBadge(state, true) + fmt.Sprintf(" %d", counts[state])
		if m.w < 38 {
			short := map[liveState]string{liveBusy: "Work", liveWaiting: "Wait", liveReady: "Ready"}
			chip = m.liveBadge(state, false) + " " + short[state] + fmt.Sprintf(" %d", counts[state])
		}
		if m.liveFiltered && m.liveFilter == state {
			chip = m.accent().Bold(true).Render("[" + ansi.Strip(chip) + "]")
		}
		start := ansi.StringWidth(line) + 2
		line += "  " + chip
		chips = append(chips, liveFilterChip{start, min(m.w, start+ansi.StringWidth(chip)), state})
	}
	return line, chips
}
