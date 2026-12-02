// Rendering: header with Nox, search bar, list, detail, footer hints, help.

package ui

import (
	"fmt"
	"github.com/jedkx/jedkx-cli/internal/nox"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/jedkx/jedkx-cli/internal/app"
	"github.com/jedkx/jedkx-cli/internal/launch"
)

// ---------------------------------------------------------------- view

func (m Model) View() string {
	return m.applyCanvas(m.viewScreen())
}

func (m Model) viewScreen() string {
	if m.w == 0 {
		return ""
	}
	if m.settings.open {
		return m.settingsView()
	}
	if m.reader.request != nil {
		return m.readerView()
	}
	if m.help {
		return m.helpView()
	}
	if m.showLog {
		return m.logView()
	}
	var b strings.Builder
	b.WriteString(m.header())
	if m.menu && m.menuWidth() == 0 { // narrow: the menu takes the screen
		b.WriteString(m.menuView())
		return b.String()
	}
	switch {
	case m.plug:
		b.WriteString(m.plugView())
	case m.lib:
		b.WriteString(m.libView())
	default:
		b.WriteString(m.searchBar())
		b.WriteString(m.liveSummary())
		b.WriteString(m.workspace())
		b.WriteString(m.footer())
	}
	if m.menu || m.menuMotion.active {
		return m.withMenu(b.String())
	}
	return b.String()
}

func (m Model) face() []string {
	if m.loading {
		if (time.Now().UnixMilli()/400)%2 == 0 {
			return moodLookLeft
		}
		return moodLookRight
	}
	if time.Now().Before(m.moodUntil) && m.mood != nil {
		return m.mood
	}
	if m.asleep {
		return asleep
	}
	if !m.cfg.Animation {
		return moodStill
	}
	return idle[m.frame].lines
}

func (m Model) header() string {
	info := m.infoLines()
	if !m.showNox() {
		return ansi.Truncate(" "+info[0]+"  "+info[2], m.w-1, "…") + "\n" + m.speech(1) + "\n"
	}
	face := m.face()
	var b strings.Builder
	for i := range face {
		left := m.styles.sNox.Render(padRight(face[i], nox.Width+2))
		right := ""
		if i < len(info) {
			right = info[i]
		}
		b.WriteString(ansi.Truncate(" "+left+right, m.w-1, "…") + "\n")
	}
	b.WriteString(m.speech(3) + "\n")
	return b.String()
}

func (m Model) infoLines() []string {
	label := func(s string) string { return m.styles.sDim.Render(padRight(strings.ToUpper(s), 10)) }
	counts := map[string]int{}
	for _, it := range m.res.Items {
		counts[it.Tool]++
	}
	var parts []string
	for _, t := range m.res.Tools {
		parts = append(parts, m.styles.toolStyle[t].Render(t)+" "+m.styles.sText.Render(fmt.Sprint(counts[t])))
	}
	sessions := m.styles.sBold.Render(fmt.Sprintf("%d chats", len(m.res.Items)))
	if len(parts) > 0 {
		sessions += m.styles.sDim.Render("  ·  ") + strings.Join(parts, m.styles.sDim.Render("  ·  "))
	}
	if m.loading {
		sessions = m.styles.sDim.Render("scanning…")
	}
	if wave := m.workingLine(); wave != "" {
		sessions += "    " + wave
	} else if state, ok := m.liveOverall(); ok {
		sessions += "   " + m.liveBadge(state, true)
	}
	lines := []string{
		m.accent().Bold(true).Render(app.Name) + "  " + m.styles.sDim.Render(app.Version),
		m.styles.sRule.Render(strings.Repeat("─", 30)),
		sessions,
	}
	if len(m.res.Items) > 0 {
		last := m.res.Items[0]
		for _, it := range m.res.Items { // most recent, ignoring pins
			if it.Updated.After(last.Updated) {
				last = it
			}
		}
		room := max(10, m.w-nox.Width-16)
		lines = append(lines,
			label("latest")+m.styles.sText.Render(ansi.Truncate(last.Label(), room, "…")),
			label("")+m.styles.sMuted.Render(last.Project())+m.styles.sDim.Render(join(" · ", last.Branch, ago(last.Updated))),
		)
	}
	if acc := m.accountLine(); acc != "" {
		lines = append(lines, label("account")+acc)
	}
	if m.notice != "" {
		var u string
		switch m.updState {
		case updDownloading:
			u = m.accent().Render("downloading "+m.notice+"…") + m.styles.sDim.Render("  keep the list open a moment")
		case updInstalled:
			u = m.styles.sOK.Render("✓ "+m.notice+" installed") + m.styles.sDim.Render("  → quit (q) and open jedkx-cli again")
		case updFailed:
			msg := "could not update"
			if m.updErr != nil {
				msg += ": " + m.updErr.Error()
			}
			u = m.styles.sWarn.Render(ansi.Truncate(msg, 50, "…")) + m.styles.sDim.Render("  → jedkx-cli update")
		default:
			u = m.accent().Render(m.notice+" available") + m.styles.sDim.Render("  → jedkx-cli update")
		}
		lines = append(lines, label("update")+u)
	}
	for _, t := range m.res.Missing {
		lines = append(lines, label("note")+m.styles.sWarn.Render(t+" is not on PATH")+m.styles.sDim.Render(" — sessions listed, cannot open"))
	}
	return lines
}

// speech is the line under Nox: what just happened, like Nox saying it.
// Bright and green / red when new, faded after a few seconds, empty before
// anything happened — the line is always there, so nothing jumps.
func (m Model) speech(indent int) string {
	if m.status == "" {
		return ""
	}
	st := m.styles.sOK
	switch {
	case m.statusBad:
		st = m.accent()
	case m.statusFaded:
		st = m.styles.sDim
	}
	tail := m.styles.sDim.Render("  " + m.statusAt.Format("15:04"))
	if m.statusBad {
		tail += m.styles.sDim.Render("  · any key")
	}
	return ansi.Truncate(strings.Repeat(" ", indent)+m.styles.sNox.Render("╰▸ ")+st.Render(m.status)+tail, m.w-1, "…")
}

// logView: the last notifications, newest first (`!`).
func (m Model) logView() string {
	var b strings.Builder
	b.WriteString("\n " + m.styles.sBold.Render("notifications") + m.styles.sDim.Render("  last "+fmt.Sprint(maxEvents)+" · ! or esc to go back") + "\n\n")
	if len(m.events) == 0 {
		b.WriteString("  " + m.styles.sDim.Render("nothing yet") + "\n")
	}
	for i := len(m.events) - 1; i >= 0; i-- {
		e := m.events[i]
		st := m.styles.sText
		if e.bad {
			st = m.accent()
		}
		b.WriteString(ansi.Truncate("  "+m.styles.sDim.Render(e.at.Format("15:04:05"))+"  "+st.Render(e.msg), m.w-1, "…") + "\n")
	}
	return b.String()
}

// accountLine: which account each tool is signed in with, dim ("claude a@b · codex c@d").
func (m Model) accountLine() string {
	var parts []string
	for _, t := range m.res.Tools {
		if e := m.accounts[t]; e != "" {
			parts = append(parts, m.styles.sDim.Render(t+" "+e))
		}
	}
	return strings.Join(parts, m.styles.sDim.Render("  ·  "))
}

func (m Model) searchBar() string {
	var left string
	switch {
	case m.tagging:
		left = m.accent().Render(" tags ") + m.rename.View()
	case m.renaming:
		left = m.accent().Render(" rename ") + m.rename.View()
	case m.searching || m.search.Value() != "":
		left = m.accent().Render(" / ") + m.search.View()
	default:
		left = m.accent().Bold(true).Background(m.styles.cSearch).Render(" / ")
		if m.w >= 28 {
			left += m.styles.sMuted.Background(m.styles.cSearch).Render("Search chats ")
		}
	}
	return m.tabHeader(left, m.styles.sDim.Render(m.searchCount()))
}

func (m Model) searchCount() string {
	return fmt.Sprintf("  %d ", len(m.view))
}

type cellHit struct{ from, to int }

func alignRow(left, right string, width int) string {
	width = max(0, width)
	rightWidth := ansi.StringWidth(right)
	if rightWidth >= width {
		return ansi.Truncate(right, width, "")
	}
	room := width - rightWidth
	left = ansi.Truncate(left, room, "…")
	return left + strings.Repeat(" ", max(0, room-ansi.StringWidth(left))) + right
}

func (m Model) tabHeader(left, right string) string {
	tabs, _ := m.tabStrip()
	return tabs + "\n" + alignRow(left, right, m.w) + "\n"
}

// Tabs keep the same row and hit regions on every page: the current one on a
// block, the library tabs behind a │, and a rule running on to the edge.
func (m Model) tabStrip() (string, []cellHit) {
	names := tabNames
	sep := " │"
	for _, compact := range [][]string{
		{"all", "claude", "codex", "archived", "skills", "plugins"},
		{"all", "cl", "cx", "arc", "lib", "mod"},
		{"A", "C", "X", "R", "L", "M"},
	} {
		if 1+ansi.StringWidth(strings.Join(names, ""))+2*len(names)+ansi.StringWidth(sep) <= m.w {
			break
		}
		names = compact
	}
	padding := " "
	if 1+ansi.StringWidth(strings.Join(names, ""))+2*len(names)+ansi.StringWidth(sep) > m.w {
		padding, sep = "", " "
	}
	var b strings.Builder
	var hits []cellHit
	x := 0
	if m.w > 2*len(names) {
		b.WriteString(" ")
		x = 1
	}
	for i, name := range names {
		if i == libTab && x+ansi.StringWidth(sep) < m.w {
			b.WriteString(m.styles.sRule.Render(sep))
			x += ansi.StringWidth(sep)
		}
		next := x + ansi.StringWidth(padding+name+padding)
		if next > m.w {
			break
		}
		if i == m.tabIndex() {
			b.WriteString(m.accent().Bold(true).Background(m.styles.cSelect).Render(padding + name + padding))
		} else {
			b.WriteString(m.styles.sDim.Render(padding + name + padding))
		}
		hits = append(hits, cellHit{x, next})
		x = next
	}
	if rest := m.w - x; rest >= 3 {
		b.WriteString(" " + m.styles.sRule.Render(strings.Repeat("─", rest-1)))
	} else {
		b.WriteString(strings.Repeat(" ", max(0, rest)))
	}
	return b.String(), hits
}

func (m Model) list(rows int) string {
	var b strings.Builder
	if len(m.view) == 0 {
		msg := "no sessions yet — run claude or codex once, then come back"
		switch {
		case m.loading:
			msg = "scanning sessions…"
		case len(m.res.Items) > 0:
			msg = "nothing matches"
		}
		b.WriteString(ansi.Truncate("  "+m.styles.sDim.Render(msg), m.w-1, "…") + "\n")
		rows--
	}
	showProject, showBranch := m.w >= 70 && m.flat, m.w >= 96
	for r := 0; r < rows; r++ {
		c := m.offset + r
		if c >= len(m.rows) {
			b.WriteString("\n")
			continue
		}
		sel := c == m.cursor
		if m.rows[c].item < 0 {
			b.WriteString(m.groupLine(m.rows[c], sel) + "\n")
			continue
		}
		it := m.res.Items[m.rows[c].item]
		indent := ""
		if !m.flat { // tree guides tie the chats to their folder
			last := c+1 >= len(m.rows) || m.rows[c+1].item < 0
			if last {
				indent = m.styles.sRule.Render("└─")
			} else {
				indent = m.styles.sRule.Render("├─")
			}
		}

		bar := m.selectionBar(c, sel)
		pin := "  "
		if it.Pinned {
			pin = m.accent().Render("● ")
		}
		if m.marked[it.Key()] { // selected for a bulk action
			pin = m.styles.sNeon.Render("✓ ")
		}
		if pin == "  " && !m.flat {
			pin = m.styles.sRule.Render("─ ") // the guide runs on to the chat
		}
		ageSt := m.styles.sDim
		if time.Since(it.Updated) < time.Hour { // fresh: easy to spot
			ageSt = m.styles.sNeon
		}
		age := ageSt.Render(padLeft(ago(it.Updated), 4))
		project, branch := "", ""
		fixed := 2 + ansi.StringWidth(indent) + 2 + 4 + 1
		tok := ""
		if m.w >= 56 { // tokens used, small, left of the time
			if c, ok := m.tokens[it.Key()]; ok && c.N > 0 {
				tok = m.styles.tokStyle(c).Render(padLeft(tokShort(c.N), 5)) + " "
			} else {
				tok = "      "
			}
			fixed += 6
		}
		// the tool's diamond leads the title; its name sits in one aligned column
		mark, tool := "", ""
		if m.w >= 24 {
			mark = m.toolGlyphOf(it.Tool) + " "
			fixed += 2
		}
		liveLabel := ""
		if session, active := m.liveChats[it.Key()]; active {
			if m.w >= 58 {
				liveLabel = padRight(m.liveBadge(session.state, true), 11)
				if session.state == liveReady && time.Now().Before(m.liveFlash[it.Key()]) {
					liveLabel = padRight(m.styles.sOK.Bold(true).Render("✦ Ready"), 11)
				}
				fixed += 11
			} else if m.w >= 24 {
				mark = m.liveBadge(session.state, false) + " "
				if session.state == liveReady && time.Now().Before(m.liveFlash[it.Key()]) {
					mark = m.styles.sOK.Bold(true).Render("✦") + " "
				}
			}
		}
		if m.w >= 40 { // narrow side pane: titles matter more than the tool name
			tool = m.styles.sDim.Render(padRight(it.Tool, 7))
			fixed += 7
		}
		if showProject {
			project = m.styles.sMuted.Render(padRight(ansi.Truncate(it.Project(), 18, "…"), 19))
			fixed += 19
		}
		if showBranch {
			branch = m.styles.sDim.Render(padRight(ansi.Truncate(it.Branch, 16, "…"), 17))
			fixed += 17
		}
		tw := max(8, m.w-fixed)
		titleSt := m.styles.sTitle
		if sel {
			titleSt = m.styles.sBold.Background(m.styles.cSelect)
		}
		title := titleSt.Render(padRight(ansi.Truncate(it.Label(), tw-1, "…"), tw))
		row := bar + indent + pin + mark + title + liveLabel + tool + project + branch + tok + age
		b.WriteString(ansi.Truncate(row, m.w, "…") + "\n")
	}
	return b.String()
}

func (m Model) detail() string {
	rule := m.styles.sRule.Render(strings.Repeat("─", m.w)) + "\n"
	it, ok := m.selected()
	if !ok {
		lines := m.folderInfo()
		for len(lines) < 2+m.previewRows() { // keep the layout still while moving
			lines = append(lines, "")
		}
		return rule + strings.Join(lines, "\n") + "\n"
	}
	w := max(10, m.w-4)
	prompt := it.Prompt
	if prompt == "" || prompt == it.Label() {
		prompt = "—"
	}
	l1 := "  " + m.styles.sDim.Render("› ") + m.styles.sMuted.Render(ansi.Truncate(prompt, w-2, "…"))
	metadata := join("  ", it.CWD, shortID(it.ID), it.Updated.Format("2006-01-02 15:04"), strings.Join(it.Tags, " "))
	if live, ok := m.liveChats[it.Key()]; ok {
		metadata = join("  ", m.liveBadge(live.state, true), live.tool, metadata)
	}
	l2 := "  " + m.styles.sDim.Render(ansi.Truncate(metadata, w, "…"))
	if !m.previewVisible() {
		return rule + l1 + "\n" + l2 + "\n"
	}
	// preview: the latest messages, newest at the bottom, one line each
	n := m.previewRows() + 1
	lines := make([]string, n)
	padding := 2
	if m.workspaceMotion.reveal && m.workspaceMotion.moving {
		padding += (drawerSteps - m.workspaceMotion.step) / 2
	}
	m.writePreview(lines, m.w, padding)
	var b strings.Builder
	b.WriteString(rule + l2 + "\n")
	b.WriteString(strings.Join(lines, "\n") + "\n")
	return b.String()
}

// folderInfo describes the folder header under the cursor: where it is, how
// many chats from which tools, and when it was last used.
func (m Model) folderInfo() []string {
	g, ok := m.onGroup()
	if !ok {
		return nil
	}
	w := max(10, m.w-4)
	items := m.groupItems(g)
	where := "your pinned chats"
	tools := map[string]int{}
	var latest time.Time
	for _, i := range items {
		it := m.res.Items[i]
		if g != pinnedGroup && where == "your pinned chats" && it.CWD != "" {
			where = it.CWD
		}
		tools[it.Tool]++
		if it.Updated.After(latest) {
			latest = it.Updated
		}
	}
	noun := "chats"
	if len(items) == 1 {
		noun = "chat"
	}
	parts := []string{fmt.Sprintf("%d %s", len(items), noun)}
	for _, t := range toolFilters[1:] {
		if n := tools[t]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", t, n))
		}
	}
	if !latest.IsZero() {
		parts = append(parts, "latest "+ago(latest)+" ago")
	}
	l1 := "  " + m.accent().Render("▸ ") + m.styles.sMuted.Render(ansi.Truncate(where, w-2, "…"))
	l2 := "  " + m.styles.sDim.Render(ansi.Truncate(strings.Join(parts, " · "), w, "…"))
	return []string{l1, l2}
}

// footer is two lines: what you can do right now, in plain words. Every line is
// cut to the width, and "? help" is always there, however narrow the panel.
func (m Model) footer() string {
	w := max(1, m.w-1)
	l1, l2 := m.footerLines()
	return "\n" + ansi.Truncate(" "+l1, w, "…") + "\n" + ansi.Truncate(" "+l2, w, "…")
}

func (m Model) footerLines() (string, string) {
	switch {
	case m.deleting: // the y / n question sits where your eyes are
		return m.accent().Render(m.status), m.keys("y", "delete", "n", "keep")
	case m.tagging:
		return m.keys("enter", "save", "esc", "cancel"), m.styles.sDim.Render("words separated by spaces; search finds them")
	case m.renaming:
		return m.keys("enter", "save", "esc", "cancel"), m.styles.sDim.Render("empty name = original title")
	case m.liveSelection != "":
		return m.keys("↑ ↓", "live sessions", "enter", "switch"), m.keys("esc", "chat list", "f6", "switch focus")
	case m.searching:
		return m.keys("enter", "open chat", "esc", "stop searching"), m.keys("ctrl+f", "search inside chats", "↑ ↓", "move")
	}
	// narrow side panel: the first line says how to resize it and move between
	// panes, the second keeps the most useful keys and "? help"
	if pane := m.paneKeys(); pane != "" && m.w < 70 {
		return pane, m.keysWrap(m.w-2, m.hints(), 1)[0]
	}
	if n := len(m.markedKeys()); n > 0 {
		return m.styles.sNeon.Render(fmt.Sprintf("%d selected", n)) + m.styles.sDim.Render("  ") + m.keys("d", "delete", "a", "archive", "p", "pin", "e", "export"),
			m.keysWrap(m.w-2, []string{"x", "select / unselect", "ctrl+a", "all", "esc", "clear"}, 1)[0]
	}
	lines := m.keysWrap(m.w-2, m.hints(), 2)
	return lines[0], lines[1]
}

// paneKeys are the terminal's own keys for panes ("" when there are no panes).
func (m Model) paneKeys() string {
	switch launch.Host() {
	case launch.HostWindowsTerminal:
		return m.keys("alt+shift+←→", "resize", "alt+←→", "switch")
	case launch.HostTmux:
		return m.keys("ctrl+b ←→", "switch", "ctrl+b alt+←→", "resize")
	}
	return ""
}

// hints are the keys that make sense for what is selected, most useful first,
// labelled in everyday words.
func (m Model) hints() []string {
	var live []string
	if m.liveRows() >= 2 {
		live = []string{"f6", "live"}
	}
	if g, ok := m.onGroup(); ok {
		action := "close group"
		if m.folded[g] {
			action = "open group"
		}
		return append(live, "enter", action, "n", "new chat here", "x", "select folder", "z", "close all", "/", "search", "v", "plain list", "ctrl+r", "refresh", "q", "quit")
	}
	if len(m.rows) == 0 {
		return append(live, "n", "new chat", "ctrl+r", "look again", "q", "quit")
	}
	// only the everyday keys; the rest are in the m menu (their keys work here too)
	return append(live, "enter", "open", "t", "new tab", "/", "search",
		"m", "more", "i", "read", "x", "select", "space", "preview", "tab", "tabs", "q", "quit")
}

// keysWrap lays key hints over up to n lines; the last line ends with "? help".
func (m Model) keysWrap(w int, pairs []string, n int) []string {
	lines := make([]string, n)
	more := m.keys("?", "help")
	l := 0
	for i := 0; i+1 < len(pairs) && l < n; i += 2 {
		item := m.keys(pairs[i], pairs[i+1])
		for l < n {
			next := item
			if lines[l] != "" {
				next = lines[l] + m.styles.sDim.Render("  ") + item
			}
			room := w
			if l == n-1 {
				room -= ansi.StringWidth(more) + 2
			}
			if ansi.StringWidth(next) <= room {
				lines[l] = next
				break
			}
			l++
		}
	}
	last := n - 1
	if lines[last] != "" {
		lines[last] += m.styles.sDim.Render("  ")
	}
	lines[last] += more
	return lines
}

func (m Model) helpView() string {
	sections := []struct {
		title string
		rows  [][2]string
	}{
		{"open", [][2]string{
			{"enter", "open beside the list (resize: alt+shift+← →)"},
			{"o", "open here, full screen"},
			{"t", "open in a new tab"},
			{"n", "new chat in the same folder, in a new tab"},
			{"space", "preview: the last messages of the chat"},
			{"i", "read and copy chat messages"},
			{"c  y", "copy the resume command (paste it in any terminal)"},
			{"e  ctrl+s", "export the whole chat as Markdown (Downloads)"},
			{"m", "more: all of the below in a panel on the right"},
			{"tab", "all · claude · codex · archived │ skills & md │ plugins & mcp"},
			{"S", "in skills & md: share skills, AGENTS.md and chats between Claude Code and Codex"},
			{"!", "notifications: what happened, with the time"},
			{"u", "continue in the other tool (Claude ↔ Codex), in a new tab"},
			{"#", "tags / a short note (search finds them)"},
			{"ctrl+k", "compact the chat (/compact), in a new tab"},
			{".", "open the project in VS Code"},
			{"alt+c", "free disk: caches, snapshots, file history"},
			{"alt+o", "delete chats older than 30 days"},
			{"alt+l", "sign in with another Claude account"},
		}},
		{"select", [][2]string{
			{"x", "select a chat — on a project: the whole folder"},
			{"ctrl+a", "select everything in view (again: clear)"},
			{"d a p e", "delete · archive · pin · export the selected"},
			{"esc", "clear the selection"},
			{"f", "open the project folder"},
		}},
		{"panes (windows terminal)", [][2]string{
			{"alt+shift+← →", "make this panel wider / narrower"},
			{"alt+← →", "jump between the list and a chat"},
			{"ctrl+shift+w", "close the focused pane"},
		}},
		{"list", [][2]string{
			{"↑ ↓", "move  (pgup pgdn g G jump)"},
			{"← →", "fold / unfold the project group"},
			{"z", "fold or unfold all groups"},
			{"v", "group by project ⇄ flat list"},
			{"s", "sort: recent → name → project → size"},
			{"/", "search · esc clears"},
			{"ctrl+f", "while searching: look inside every chat's messages (runs by itself when nothing matches)"},
			{"search", `words in any order, typos forgiven · "exact words" · -leave-out`},
			{"filters", "tool:codex  p:project  b:branch  #tag  since:3d  older:30d  is:pinned"},
		}},
		{"session", [][2]string{
			{"p", "pin"},
			{"r", "rename (only here; tool files untouched)"},
			{"a", "archive · the archived tab shows them (a again: back)"},
			{"d", "delete for good (asks y/n)"},
		}},
		{"other", [][2]string{
			{"ctrl+r", "refresh chats (also when you come back) and check for an update"},
			{"q esc", "quit"},
		}},
	}
	kw := 7
	var b strings.Builder
	line := func(s string) { b.WriteString(ansi.Truncate(s, max(1, m.w-1), "…") + "\n") }
	line(" " + m.styles.sBold.Render(app.Name) + m.styles.sDim.Render("  keys"))
	for _, s := range sections {
		line("")
		line(" " + m.styles.sDim.Render(strings.ToUpper(s.title)))
		for _, r := range s.rows {
			line("  " + m.accent().Bold(true).Render(padRight(r[0], kw)) + m.styles.sMuted.Render(r[1]))
		}
	}
	line("")
	line(" " + m.styles.sDim.Render("? or esc to go back"))
	return strings.TrimSuffix(b.String(), "\n")
}

// ---------------------------------------------------------------- helpers

func (m Model) keys(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, m.accent().Bold(true).Render(pairs[i])+" "+m.styles.sDim.Render(pairs[i+1]))
	}
	return strings.Join(parts, m.styles.sDim.Render("  "))
}

func padRight(s string, w int) string {
	if d := w - ansi.StringWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func padLeft(s string, w int) string {
	if d := w - ansi.StringWidth(s); d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}

func join(sep string, parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	s := strings.Join(out, sep)
	if s != "" && sep == " · " {
		return sep + s
	}
	return s
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func ago(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 14*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dw", int(d.Hours()/24/7))
	}
	return t.Format("2006")
}

// beside opens next to the list when the terminal can split (Windows Terminal, tmux), else here.
