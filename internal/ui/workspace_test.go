package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jedkx/jedkx-cli/internal/config"
	"github.com/jedkx/jedkx-cli/internal/source"
)

func TestMouseWorkspaceSelectsFiltersAndResizes(t *testing.T) {
	var current tea.Model = New(config.Default())
	current, _ = current.Update(tea.WindowSizeMsg{Width: 120, Height: 28})
	current, _ = current.Update(loadedMsg(fakeResult()))
	m := current.(Model)
	m.cfg.Animation, m.cfg.Mouse = false, true
	m.liveChats = map[string]liveChat{
		m.res.Items[0].Key(): {state: liveWaiting},
		m.res.Items[1].Key(): {state: liveBusy},
	}
	click := func(model Model, x, y int, button tea.MouseButton) Model {
		next, _ := model.Update(tea.MouseMsg{X: x, Y: y, Button: button, Action: tea.MouseActionPress})
		return next.(Model)
	}
	_, chips := m.liveChips(m.liveCounts())
	for _, chip := range chips {
		if chip.state == liveWaiting {
			m = click(m, chip.from, m.headerRows()+2, tea.MouseButtonLeft)
			break
		}
	}
	if !m.liveFiltered || len(m.view) != 1 || m.res.Items[m.view[0]].Key() != m.res.Items[0].Key() {
		t.Fatal("clicking Waiting did not filter the list")
	}
	for i, row := range m.rows {
		if row.item >= 0 {
			m = click(m, 10, m.listTop()+i-m.offset, tea.MouseButtonLeft)
			break
		}
	}
	if m.selectedKey() != m.res.Items[0].Key() || !m.sidePreview() {
		t.Fatal("clicking a row did not select its preview")
	}
	m.preview = []source.Turn{{User: true, Text: "An example prompt"}, {Text: "A preview reply"}}
	if !strings.Contains(ansi.Strip(m.View()), "A preview reply") {
		t.Fatal("selected chat reply was not drawn")
	}
	old := m.listWidth()
	m = click(m, old, m.listTop(), tea.MouseButtonLeft)
	next, _ := m.Update(tea.MouseMsg{X: old - 7, Y: m.listTop(), Action: tea.MouseActionMotion})
	m = next.(Model)
	if m.listWidth() != old-7 {
		t.Fatal("preview divider did not follow the mouse")
	}
	next, _ = m.Update(tea.MouseMsg{X: old - 7, Action: tea.MouseActionRelease})
	m = next.(Model)
	m = click(m, 8, m.listTop()+m.cursor-m.offset, tea.MouseButtonRight)
	if !m.menu || !strings.Contains(ansi.Strip(m.View()), "Open in a new tab") {
		t.Fatal("right click did not open the chat actions")
	}
}

func TestNarrowMousePreviewAndWheel(t *testing.T) {
	var current tea.Model = New(config.Default())
	current, _ = current.Update(tea.WindowSizeMsg{Width: 46, Height: 27})
	current, _ = current.Update(loadedMsg(fakeResult()))
	m := current.(Model)
	m.cfg.Animation = false
	for i, row := range m.rows {
		if row.item >= 0 {
			current, _ = m.Update(tea.MouseMsg{X: 6, Y: m.listTop() + i, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
			m = current.(Model)
			break
		}
	}
	if m.sidePreview() || !m.previewVisible() {
		t.Fatal("narrow chat selection did not open the inline preview")
	}
	m.preview = make([]source.Turn, 20)
	y := m.listTop() + m.listRows() + 2
	current, _ = m.Update(tea.MouseMsg{X: 8, Y: y, Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress})
	if current.(Model).previewScroll != 3 {
		t.Fatal("scrolling over the preview should scroll its messages")
	}
}

func TestMouseClickImmediatelyAfterWheel(t *testing.T) {
	var state wheelClick
	state.normalize(tea.MouseEvent{Button: tea.MouseButtonWheelUp})
	if _, ok := state.normalize(tea.MouseEvent{X: 5, Y: 7, Action: tea.MouseActionPress}); ok {
		t.Fatal("an ambiguous press must wait for the button identity")
	}
	event, ok := state.normalize(tea.MouseEvent{X: 5, Y: 7, Button: tea.MouseButtonRight, Action: tea.MouseActionRelease})
	if !ok || event.Button != tea.MouseButtonRight || event.Action != tea.MouseActionPress {
		t.Fatal("the first right click after scrolling was lost")
	}
}

func TestLiveKeyboardScrollsAndOpensTheSelectedSession(t *testing.T) {
	t.Setenv("WT_SESSION", "")
	t.Setenv("TMUX", "")
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	m := New(config.Default())
	m.w, m.h = 52, 23
	m.liveChats = map[string]liveChat{
		"claude:first":  {state: liveWaiting, name: "First"},
		"claude:second": {state: liveBusy, name: "Second"},
		"claude:third":  {state: liveIdle, name: "Third"},
	}
	var current tea.Model = m
	for _, key := range []tea.KeyType{tea.KeyF6, tea.KeyDown, tea.KeyDown} {
		current, _ = current.Update(tea.KeyMsg{Type: key})
	}
	m = current.(Model)
	if m.liveSelection != "claude:third" || !strings.Contains(ansi.Strip(m.liveSummary()), "Third") {
		t.Fatal("Down should reach a live session beyond the visible rows")
	}
	next, cmd := m.update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("Enter should route to the focused live session")
	}
	msg, ok := cmd().(focusMsg)
	if !ok || msg.title != "Third" {
		t.Fatalf("Enter routed to %#v, want Third", msg)
	}
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEscape})
	if next.(Model).liveSelection != "" {
		t.Fatal("Escape should return focus to the chat list")
	}
}

func TestLiveTitleClickRoutesToTheExistingChat(t *testing.T) {
	m := New(config.Default())
	m.w, m.h = 112, 30
	m.liveChats = map[string]liveChat{"claude:fixture": {state: liveWaiting, name: "Fixture chat"}}
	_, cmd := m.update(tea.MouseMsg{
		X: 6, Y: m.headerRows() + 3, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress,
	})
	if cmd == nil {
		t.Fatal("clicking a named live chat must attempt to focus it")
	}
}

func TestChatDoubleClickUsesTheOpenAction(t *testing.T) {
	var current tea.Model = New(config.Default())
	current, _ = current.Update(tea.WindowSizeMsg{Width: 52, Height: 27})
	current, _ = current.Update(loadedMsg(fakeResult()))
	m := current.(Model)
	for i, row := range m.rows {
		if row.item >= 0 && m.res.Items[row.item].Tool == "claude" {
			event := tea.MouseMsg{X: 7, Y: m.listTop() + i - m.offset, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress}
			current, _ = m.Update(event)
			m = current.(Model)
			if m.checkingClaude || m.selectedKey() == "" {
				t.Fatal("one click should only select the chat")
			}
			// The preview grows downward after the first click. Use the new visible row.
			event.Y = m.listTop() + m.cursor - m.offset
			current, cmd := m.Update(event)
			if !current.(Model).checkingClaude || cmd == nil {
				t.Fatal("double-click should run the same Claude open check as Enter")
			}
			return
		}
	}
	t.Fatal("fixture has no Claude row")
}
