package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/charmbracelet/x/ansi"
	"github.com/jedkx/jedkx-cli/internal/config"
)

func TestLiveStripMovesOnlyWhileWorkingAndFocused(t *testing.T) {
	m := New(config.Default())
	m.cfg.Animation = true
	m.w, m.h = 110, 28
	if cmd := m.updateLiveSnapshot(liveSnapshot{chats: map[string]liveChat{"claude:a": {state: liveIdle}}}); m.livePulsing || cmd != nil {
		t.Fatal("an idle session must not start the strip")
	}
	m.updateLiveSnapshot(liveSnapshot{chats: map[string]liveChat{"claude:a": {state: liveBusy}}})
	if !m.livePulsing {
		t.Fatal("a working session should start the strip")
	}
	if ansi.Strip(m.workingLine()) != workingLabel {
		t.Fatal("a working chat should show the label")
	}
	before := workingLight(m.liveFrame)
	next, _ := m.Update(livePulse{})
	m = next.(Model)
	if m.liveFrame != 1 || workingLight(m.liveFrame) != before+1 {
		t.Fatal("a pulse should move the light one letter right")
	}
	next, _ = m.Update(tea.BlurMsg{})
	next, _ = next.(Model).Update(livePulse{})
	if m = next.(Model); m.livePulsing || m.liveFrame != 1 {
		t.Fatal("the strip must stop while the window is in the background")
	}
}
