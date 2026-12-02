package ui

import (
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// The m menu: things you need now and then, so the list itself keeps few keys.
// It opens as a panel on the right, over the detail side of the list, so the
// chats stay in view; every line has its own key (m then that key).

type menuItem struct {
	key, label string
	act        func(Model) (tea.Model, tea.Cmd)
	section    string // a heading above the first line of a group
}

// press runs a list key as if it was typed.
func press(s string) func(Model) (tea.Model, tea.Cmd) {
	return func(m Model) (tea.Model, tea.Cmd) {
		var k tea.KeyMsg
		switch s {
		case "ctrl+k":
			k = tea.KeyMsg{Type: tea.KeyCtrlK}
		case "ctrl+o":
			k = tea.KeyMsg{Type: tea.KeyCtrlO}
		case "y":
			k = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")}
		case "ctrl+r":
			k = tea.KeyMsg{Type: tea.KeyCtrlR}
		default:
			k = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
		}
		return m.updateKeys(k)
	}
}

// self runs jedkx-cli itself in this terminal (the list waits and comes back).
func self(args ...string) func(Model) (tea.Model, tea.Cmd) {
	return func(m Model) (tea.Model, tea.Cmd) {
		exe, err := os.Executable()
		if err != nil {
			m.say(err.Error(), true)
			return m, nil
		}
		return m.run(exec.Command(exe, append(args, "--pause")...), "jedkx-cli", here, "")
	}
}

func (m Model) menuItems() []menuItem {
	archive := "Archive"
	if m.archived {
		archive = "Restore"
	}
	if len(m.markedKeys()) > 0 {
		archive = "Archive or restore the selected"
	}
	pin := "Pin to the top"
	if it, ok := m.selected(); ok && it.Pinned {
		pin = "Unpin"
	}
	if m.chatMenu {
		return []menuItem{
			{"enter", "Open", func(m Model) (tea.Model, tea.Cmd) { return m.open(beside()) }, ""},
			{"t", "Open in a new tab", press("t"), ""},
			{"p", pin, press("p"), ""},
			{"r", "Rename", press("r"), ""},
			{"a", archive, press("a"), ""},
		}
	}
	view := "Plain list"
	if m.flat {
		view = "Group by project"
	}
	return []menuItem{
		{"enter", "Open", func(m Model) (tea.Model, tea.Cmd) { return m.open(beside()) }, "Chat"},
		{"t", "Open in a new tab", press("t"), ""},
		{"o", "Open here, full screen", press("o"), ""},
		{"u", "Continue in the other tool", press("u"), ""},
		{"i", "Read and copy messages", press("i"), ""},
		{"ctrl+k", "Compact", press("ctrl+k"), ""},
		{"p", pin, press("p"), "Organize"},
		{"r", "Rename", press("r"), ""},
		{"#", "Tags and note", press("#"), ""},
		{"a", archive, press("a"), ""},
		{"d", "Delete", press("d"), ""},
		{"e", "Export as Markdown", press("e"), "Share"},
		{"y", "Copy resume command", press("y"), ""},
		{"f", "Open folder", press("f"), ""},
		{".", "Open folder in VS Code", press("ctrl+o"), ""},
		{"s", "Sort", press("s"), "List"},
		{"v", view, press("v"), ""},
		{"ctrl+r", "Refresh", press("ctrl+r"), ""},
		{",", "Settings", press(","), "jedkx"},
		{"alt+c", "Free disk space", self("clean"), ""},
		{"alt+o", "Delete chats older than 30 days", self("clean", "--older", "30"), ""},
		{"alt+l", "Sign in to another Claude account", func(m Model) (tea.Model, tea.Cmd) {
			return m.run(exec.Command("claude", "/login"), "claude login", newTab, "")
		}, ""},
		{"!", "Notifications", press("!"), ""},
	}
}

func (m Model) updateMenu(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.menuItems()
	switch s := k.String(); s {
	case "esc", "m", "q":
		m.menu = false
	case "ctrl+c":
		return m, tea.Quit
	case "up", "shift+tab":
		m.menuCursor = (m.menuCursor - 1 + len(items)) % len(items)
	case "down", "tab":
		m.menuCursor = (m.menuCursor + 1) % len(items)
	case "enter":
		m.menu = false
		return items[m.menuCursor].act(m)
	default:
		for _, it := range items {
			if it.key == s {
				m.menu = false
				return it.act(m)
			}
		}
	}
	return m, nil
}

// menuWidth is the right panel's width; 0 = too narrow, the menu takes the screen.
func (m Model) menuWidth() int {
	if m.w < 72 {
		return 0
	}
	if m.menuColumns > 0 {
		return max(28, min(m.menuColumns, m.w-28))
	}
	return min(60, m.w*11/20)
}

type menuRow struct {
	text string
	item int
}

func (m Model) menuRows(w, h int) []menuRow {
	fit := func(s string) string { return ansi.Truncate(s, w, "…") }
	sub := "for the chats and the tools"
	if it, ok := m.selected(); ok {
		sub = it.Label()
	}
	title := "Actions"
	if m.chatMenu {
		title = "Chat actions"
	}
	head := []menuRow{{fit(" " + m.styles.sBold.Render(title) + m.styles.sDim.Render("  "+sub)), -1}, {"", -1}}
	foot := []menuRow{{"", -1}, {fit(" " + m.keys("↑ ↓", "move", "enter", "run", "esc", "close")), -1}}
	items := m.menuItems()
	base := len(head) + len(foot) + len(items)
	headings := h >= base+3 // a heading per group
	gaps := h >= base+5     // and a blank line between groups
	var body []menuRow
	for i, it := range items {
		if it.section != "" && headings {
			if i > 0 && gaps {
				body = append(body, menuRow{"", -1})
			}
			body = append(body, menuRow{fit("  " + m.styles.sDim.Bold(true).Render(strings.ToUpper(it.section))), -1})
		}
		bar, label := "  ", m.styles.sTitle.Render(it.label)
		if i == m.menuCursor {
			bar, label = m.accent().Bold(true).Render("▌ "), m.styles.sBold.Render(it.label)
		}
		gap := strings.Repeat(" ", max(1, w-3-ansi.StringWidth(it.label)-ansi.StringWidth(it.key)))
		body = append(body, menuRow{fit(bar + label + gap + m.styles.sDim.Render(it.key)), i})
	}
	// keep the cursor line in view when the panel is short
	room := max(1, h-len(head)-len(foot))
	if len(body) > room {
		at := 0
		for i, l := range body {
			if l.item == m.menuCursor {
				at = i
			}
		}
		start := max(0, min(at-room/2, len(body)-room))
		body = body[start : start+room]
	}
	for len(body) < room { // the panel runs down to the footer
		body = append(body, menuRow{"", -1})
	}
	return append(append(head, body...), foot...)
}

func (m Model) menuLines(w, h int) []string {
	rows := m.menuRows(w, h)
	lines := make([]string, len(rows))
	for i, row := range rows {
		lines[i] = row.text
	}
	return lines
}

// menuView is the full-screen menu for narrow terminals.
func (m Model) menuView() string {
	return strings.Join(m.menuLines(m.w-1, max(8, m.h-m.headerRows())), "\n")
}

// withMenu lays the menu panel over the right side of the list screen, from
// below the search line down to just above the key hints.
func (m Model) withMenu(screen string) string {
	pw := m.menuWidth()
	if pw == 0 {
		return screen
	}
	visible := m.drawerWidth(pw)
	lines := strings.Split(screen, "\n")
	top, bottom := m.drawerRows(len(lines))
	panel := m.menuLines(pw-2, bottom-top)
	left := m.w - visible
	for i, p := range panel {
		r := top + i
		if r >= bottom {
			break
		}
		base := padRight(ansi.Truncate(lines[r], left, ""), left)
		rule := m.styles.sRule
		if m.draggingMenu {
			rule = m.accent()
		}
		lines[r] = base + ansi.Truncate(rule.Render("│")+" "+p, visible, "")
	}
	return strings.Join(lines, "\n")
}

func (m Model) drawerRows(height int) (int, int) {
	top, bottom := m.headerRows()+2, height-3
	if bottom-top < 6 {
		return 0, height
	}
	return top, bottom
}
