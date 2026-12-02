package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) hasDrawerMouse() bool {
	return m.menu && m.menuWidth() > 0 && !m.settings.open && !m.lib && !m.plug &&
		m.reader.request == nil && !m.help && !m.showLog
}

func (m *Model) updateDrawerMouse(previous Model) tea.Cmd {
	enabled := m.cfg.Mouse && (m.mouseWorkspace() || m.settings.open && !m.settings.editing)
	if !m.hasDrawerMouse() {
		m.draggingMenu = false
	}
	if !enabled || !m.sidePreview() {
		m.previewDrag = false
	}
	if enabled == (previous.cfg.Mouse && (previous.mouseWorkspace() || previous.settings.open && !previous.settings.editing)) {
		return nil
	}
	if enabled {
		return tea.EnableMouseCellMotion
	}
	return tea.DisableMouse
}

func (m *Model) resizeDrawer(event tea.MouseEvent) {
	if !m.hasDrawerMouse() {
		return
	}
	switch event.Action {
	case tea.MouseActionPress:
		if event.Button != tea.MouseButtonLeft || m.menuMotion.active {
			return
		}
		top, bottom := m.drawerRows(strings.Count(m.viewScreen(), "\n") + 1)
		m.draggingMenu = event.X == m.w-m.menuWidth() && event.Y >= top && event.Y < bottom
	case tea.MouseActionMotion:
		if m.draggingMenu {
			m.menuColumns = max(28, min(m.w-event.X, m.w-28))
		}
	case tea.MouseActionRelease:
		m.draggingMenu = false
	}
}

const drawerSteps = 8

type drawerMotion struct {
	active bool
	step   int
	rev    uint64
}

type drawerTick uint64

func (m *Model) updateDrawer(wasOpen bool, msg tea.Msg) tea.Cmd {
	d := &m.menuMotion
	if !m.cfg.Animation || m.menuWidth() == 0 || m.settings.open || m.lib || m.plug ||
		m.reader.request != nil || m.help || m.showLog {
		d.active = false
		return nil
	}
	if wasOpen != m.menu {
		d.rev++
		if !d.active {
			d.step = 1
			if wasOpen {
				d.step = drawerSteps
			}
		}
		d.active = true
		return nextDrawerFrame(d.rev)
	}
	if frame, ok := msg.(drawerTick); ok && d.active && uint64(frame) == d.rev {
		if m.menu {
			d.step++
		} else {
			d.step--
		}
		d.active = d.step > 0 && d.step < drawerSteps
		if d.active {
			return nextDrawerFrame(d.rev)
		}
	}
	return nil
}

func nextDrawerFrame(rev uint64) tea.Cmd {
	return tea.Tick(20*time.Millisecond, func(time.Time) tea.Msg { return drawerTick(rev) })
}

func (m Model) drawerWidth(full int) int {
	if !m.menuMotion.active {
		return full
	}
	// Ease in and out so both ends of the drawer travel settle smoothly.
	step := m.menuMotion.step
	scale := drawerSteps * drawerSteps * drawerSteps
	return max(1, full*step*step*(3*drawerSteps-2*step)/scale)
}
