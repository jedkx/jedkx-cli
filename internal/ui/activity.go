package ui

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jedkx/jedkx-cli/internal/launch"
	"github.com/jedkx/jedkx-cli/internal/source"
	claudesource "github.com/jedkx/jedkx-cli/internal/source/claude"
)

type liveState uint8

const (
	liveOpen liveState = iota
	liveIdle
	liveReady
	liveBusy
	liveWaiting
)

type liveChat struct {
	state      liveState
	name       string
	tool       string
	background bool
	cwd        string
}

type liveSnapshot struct {
	chats map[string]liveChat
	err   error
}

// livePulse steps the live strip while a session works (see stepLivePulse).
type livePulse struct{}

// liveFlashEnd redraws once a "just finished" highlight has run out.
type liveFlashEnd struct{}

// liveFlashFor is how long a finished turn stays highlighted.
const liveFlashFor = 480 * time.Millisecond

func (m Model) readLiveChats() tea.Cmd {
	paths := make(map[string]string)
	for _, item := range m.res.Items {
		if item.Tool == "claude" {
			paths[item.ID] = item.Path
		}
	}
	showClaude, showCodex := m.cfg.ShowClaude, m.cfg.ShowCodex
	return func() tea.Msg {
		chats := make(map[string]liveChat)
		for _, session := range launch.OpenSessions() {
			if strings.HasPrefix(session.Key, "claude:") && showClaude || strings.HasPrefix(session.Key, "codex:") && showCodex {
				chats[session.Key] = liveChat{state: liveOpen, name: source.CleanText(session.Title, 96)}
			}
		}
		var err error
		if showClaude {
			var sessions []launch.ClaudeSession
			sessions, err = launch.ClaudeSessions()
			for _, session := range sessions {
				if session.ID == "" {
					continue
				}
				state := parseLiveState(session.Status)
				chat := liveChat{state: state, name: source.CleanText(session.Name, 96), background: session.Kind == "background", cwd: session.CWD}
				if path := paths[session.ID]; path != "" && (state == liveBusy || state == liveWaiting) {
					chat.tool = claudesource.PendingTool(path)
					if chat.tool == "AskUserQuestion" {
						chat.state = liveWaiting
					}
				}
				key := "claude:" + session.ID
				if chat.name == "" {
					chat.name = chats[key].name
				}
				chats[key] = chat
			}
		}
		return liveSnapshot{chats, err}
	}
}

func parseLiveState(status string) liveState {
	switch strings.ToLower(status) {
	case "busy", "working", "running":
		return liveBusy
	case "waiting", "blocked", "permission", "awaiting_input", "awaiting_permission", "needs_input", "needs_approval":
		return liveWaiting
	case "done", "completed", "ready":
		return liveReady
	case "idle":
		return liveIdle
	default:
		return liveOpen
	}
}

func (m *Model) updateLiveSnapshot(msg liveSnapshot) tea.Cmd {
	newChat, flash := false, false
	for key, chat := range msg.chats {
		previous, known := m.liveChats[key]
		newChat = newChat || (!known && !m.loading)
		if chat.state == liveIdle && (previous.state == liveBusy || previous.state == liveWaiting || previous.state == liveReady) {
			chat.state = liveReady
			msg.chats[key] = chat
		}
		if chat.state == liveReady && (previous.state == liveBusy || previous.state == liveWaiting) && m.cfg.Animation {
			if m.liveFlash == nil {
				m.liveFlash = make(map[string]time.Time)
			}
			m.liveFlash[key] = time.Now().Add(liveFlashFor)
			flash = true
		}
	}
	m.liveChats = msg.chats
	if _, ok := m.liveChats[m.liveSelection]; !ok {
		m.liveSelection = ""
	}
	if m.liveFiltered {
		keep := m.selectedKey()
		m.refilter()
		m.selectKey(keep)
	}
	m.clamp()
	// No timer: the snapshot is read again whenever the list is (start, coming
	// back to it, a rescan), not at a fixed rate (CLAUDE.md › Light).
	var cmds []tea.Cmd
	if newChat {
		cmds = append(cmds, m.load())
	}
	if flash {
		cmds = append(cmds, tea.Tick(liveFlashFor, func(time.Time) tea.Msg { return liveFlashEnd{} }))
	}
	cmds = append(cmds, m.startLivePulse())
	return tea.Batch(cmds...)
}

// The live strip moves only while a session is working, the window has the
// focus and animation is on: one tick per frame, no loop otherwise. While it
// moves it also reads the live status again every few seconds.
const (
	livePulseEvery   = 120 * time.Millisecond
	liveRefreshEvery = 40 // frames: about five seconds
)

func (m Model) pulseWanted() bool {
	return m.cfg.Animation && !m.blurred && m.hasBusyChat()
}

func (m *Model) startLivePulse() tea.Cmd {
	if m.livePulsing || !m.pulseWanted() {
		return nil
	}
	m.livePulsing = true
	return tea.Tick(livePulseEvery, func(time.Time) tea.Msg { return livePulse{} })
}

func (m *Model) stepLivePulse() tea.Cmd {
	m.livePulsing = false
	if !m.pulseWanted() {
		return nil
	}
	m.liveFrame++
	cmds := []tea.Cmd{m.startLivePulse()}
	if m.liveFrame%liveRefreshEvery == 0 {
		cmds = append(cmds, m.readLiveChats())
	}
	return tea.Batch(cmds...)
}

// workingLine is "Claude working" with a light sweeping across it left to
// right while a Claude chat works, the way Claude's own "Thinking…" glimmers
// (the jedkx mod draws the same above Claude's prompt). One step per live pulse.
const workingLabel = "Claude working"

// workingLight is where the light is at step frame: off the left edge, along
// the label, then resting past the end for a few steps.
func workingLight(frame int) int {
	const rest = 8
	return frame%(len([]rune(workingLabel))+rest) - 1
}

func (m Model) workingLine() string {
	if !m.hasBusyChat() {
		return ""
	}
	chars := []rune(workingLabel)
	head := workingLight(m.liveFrame)
	var b strings.Builder
	for x, ch := range chars {
		switch d := math.Abs(float64(x - head)); {
		case d < 1:
			b.WriteString(m.styles.sBold.Render(string(ch)))
		case d < 2.5:
			b.WriteString(m.accent().Render(string(ch)))
		default:
			b.WriteString(m.accent().Faint(true).Render(string(ch)))
		}
	}
	return b.String()
}

// liveTrace was the strip's moving line; the wave now sits in the header.
func (m Model) liveTrace(width int) string { return "" }

// liveOverall is the state worth showing next to Nox: waiting beats working,
// and a just-finished turn shows Ready while its highlight lasts.
func (m Model) liveOverall() (liveState, bool) {
	waiting, busy := false, false
	for _, chat := range m.liveChats {
		waiting = waiting || chat.state == liveWaiting
		busy = busy || chat.state == liveBusy
	}
	if waiting {
		return liveWaiting, true
	}
	if busy {
		return liveBusy, true
	}
	return liveReady, len(m.liveFlash) > 0
}

func (m Model) hasBusyChat() bool {
	for _, chat := range m.liveChats {
		if chat.state == liveBusy {
			return true
		}
	}
	return false
}

func (m Model) liveBadge(state liveState, label bool) string {
	glyph, word, style := "○", "Open", m.styles.sDim
	switch state {
	case liveBusy:
		frames := [...]string{"◐", "◓", "◑", "◒"}
		glyph, word, style = frames[(m.liveFrame/2)%len(frames)], "Working", m.accent()
	case liveWaiting:
		glyph, word, style = "!", "Waiting", m.styles.sWarn
	case liveReady:
		glyph, word, style = "✓", "Ready", m.styles.sOK
	case liveIdle:
		word = "Idle"
	}
	if label {
		glyph += " " + word
	}
	return style.Render(glyph)
}

func (m Model) liveRows() int {
	if m.h < 17 {
		return 0
	}
	if len(m.liveChats) == 0 {
		if m.liveFiltered {
			return 1
		}
		return 0
	}
	if m.h >= 23 && len(m.liveChats) > 1 {
		return 3
	}
	return 2
}

func (m Model) liveSummary() string {
	if m.liveRows() == 0 {
		return ""
	}
	counts := m.liveCounts()
	keys := m.liveDisplayKeys()
	line, _ := m.liveChips(counts)
	if counts[liveOpen]+counts[liveIdle] > 0 {
		line += "  " + m.styles.sDim.Render(fmt.Sprintf("○ Open %d", counts[liveOpen]+counts[liveIdle]))
	}
	hint := ""
	if m.w >= 88 && len(keys) > 0 {
		hint = m.styles.sDim.Render("  f6")
	}
	if trace := m.liveTrace(m.w - ansi.StringWidth(line) - ansi.StringWidth(hint) - 4); trace != "" {
		line += "   " + trace
	}
	line += hint
	lines := []string{ansi.Truncate(line, m.w, "…")}
	for _, key := range keys {
		chat := m.liveChats[key]
		name := chat.name
		for _, item := range m.res.Items {
			if item.Key() == key {
				name = item.Label()
				break
			}
		}
		if name == "" {
			name = strings.SplitN(key, ":", 2)[0] + " session"
		}
		prefix := " " + m.liveBadge(chat.state, false) + " "
		suffix := ""
		if chat.tool != "" && m.w >= 32 {
			suffix = m.styles.sDim.Render("  · " + chat.tool)
		}
		name = ansi.Truncate(name, max(1, m.w-ansi.StringWidth(prefix+suffix)), "…")
		line := ansi.Truncate(prefix+name+suffix, m.w, "…")
		if key == m.liveSelection {
			line = m.accent().Render("▌") + line[1:]
			line = m.styles.sBold.Background(m.styles.cSelect).Render(padRight(line, m.w))
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n") + "\n"
}

func (m Model) sortedLiveKeys() []string {
	keys := make([]string, 0, len(m.liveChats))
	for key := range m.liveChats {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if order := int(m.liveChats[b].state) - int(m.liveChats[a].state); order != 0 {
			return order
		}
		return strings.Compare(a, b)
	})
	return keys
}

func (m Model) liveDisplayKeys() []string {
	keys := m.sortedLiveKeys()
	room := min(len(keys), max(0, m.liveRows()-1))
	start := max(0, slices.Index(keys, m.liveSelection)-room+1)
	if room == 0 {
		return nil
	}
	return keys[start : start+room]
}

func (m Model) liveKeys(key string) (Model, tea.Cmd, bool) {
	if m.liveRows() < 2 {
		m.liveSelection = ""
		return m, nil, false
	}
	keys := m.sortedLiveKeys()
	index := slices.Index(keys, m.liveSelection)
	switch key {
	case "f6":
		if index < 0 {
			m.liveSelection = keys[0]
		} else {
			m.liveSelection = ""
		}
		return m, nil, true
	case "up", "k", "ctrl+p":
		if index >= 0 {
			m.liveSelection = keys[max(0, index-1)]
			return m, nil, true
		}
		if m.cursor == 0 {
			shown := m.liveDisplayKeys()
			m.liveSelection = shown[len(shown)-1]
			return m, nil, true
		}
	}
	if index < 0 {
		return m, nil, false
	}
	switch key {
	case "enter":
		next, cmd := m.openLiveChat(m.liveSelection)
		return next, cmd, true
	case "down", "j", "ctrl+n":
		if index+1 < len(keys) {
			m.liveSelection = keys[index+1]
		} else {
			m.liveSelection = ""
			m.cursor, m.offset = 0, 0
			m.clamp()
		}
	case "esc":
		m.liveSelection = ""
	default:
		m.liveSelection = ""
		return m, nil, false
	}
	return m, nil, true
}

func (m Model) openLiveChat(key string) (Model, tea.Cmd) {
	chat, exists := m.liveChats[key]
	opened, owned := launch.IsOpen(key)
	if !exists && !owned {
		return m, nil
	}
	if exists {
		m.liveSelection = key
	}
	m.searching = false
	m.search.Blur()
	if owned {
		return m, func() tea.Msg {
			if opened.Where == "pane" && launch.FocusOwnedPane(opened.PID) {
				return paneFocusMsg(true)
			}
			return focusMsg{opened.Title, launch.Focus(opened.Title, chat.name)}
		}
	}
	if id, claude := strings.CutPrefix(key, "claude:"); chat.background && claude && id != "" && !strings.HasPrefix(id, "-") {
		cmd := exec.Command("claude", "attach", id)
		if stat, err := os.Stat(chat.cwd); err == nil && stat.IsDir() {
			cmd.Dir = chat.cwd
		}
		return m.run(cmd, chat.name, beside(), key)
	}
	if chat.name != "" {
		return m, func() tea.Msg { return focusMsg{chat.name, launch.Focus(chat.name)} }
	}
	m.say("this session has no terminal title · switch to its original client", true)
	return m, nil
}
