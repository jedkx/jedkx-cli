package ui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) mouseWorkspace() bool {
	return !m.settings.open && !m.lib && !m.plug && !m.help && !m.showLog &&
		m.reader.request == nil && !m.deleting && !m.renaming && !m.tagging
}

func (m Model) liveCounts() (counts [5]int) {
	for _, chat := range m.liveChats {
		counts[chat.state]++
	}
	return counts
}

func (m Model) updateMouse(event tea.MouseEvent) (tea.Model, tea.Cmd) {
	event, ok := m.wheelClick.normalize(event)
	if !ok {
		return m, nil
	}
	if m.settings.open && !m.settings.editing {
		return m.mouseSettings(event)
	}
	if event.Action == tea.MouseActionPress && event.Button == tea.MouseButtonLeft &&
		!m.menu && !m.settings.open && !m.help && !m.showLog && m.reader.request == nil &&
		!m.deleting && !m.renaming && !m.tagging && !m.shareAsk && !m.plugAsk {
		if event.Y == m.headerRows() {
			_, tabs := m.tabStrip()
			for i, hit := range tabs {
				if event.X >= hit.from && event.X < hit.to {
					return m.setTab(i)
				}
			}
		}
	}
	if m.menu {
		return m.mouseMenu(event)
	}
	if !m.mouseWorkspace() {
		return m, nil
	}
	if event.Action == tea.MouseActionRelease {
		m.previewDrag = false
		return m, nil
	}
	if event.Action == tea.MouseActionMotion {
		if m.previewDrag && m.sidePreview() {
			m.previewColumns = max(28, min(m.w-event.X-1, m.w-46))
		}
		return m, nil
	}
	top := m.listTop()
	bottom := top + m.listRows()
	if event.Button == tea.MouseButtonWheelUp || event.Button == tea.MouseButtonWheelDown {
		step := 3
		if event.Button == tea.MouseButtonWheelUp {
			step = -step
		}
		if m.previewVisible() && ((m.sidePreview() && event.X > m.listWidth() && event.Y >= top && event.Y < bottom) ||
			(!m.sidePreview() && event.Y > bottom && event.Y <= bottom+2+m.previewRows())) {
			room := m.previewRows() + 1
			if m.sidePreview() {
				room = m.listRows() - 3
			}
			m.previewScroll = max(0, min(m.previewScroll-step, len(m.preview)-max(1, room)))
		} else if event.Y >= top && event.Y < bottom {
			for range 3 {
				if step < 0 {
					m = m.move("up")
				} else {
					m = m.move("down")
				}
			}
		}
		return m, nil
	}
	if event.Action != tea.MouseActionPress {
		return m, nil
	}
	if event.Button == tea.MouseButtonLeft && event.Y == m.headerRows()+1 && event.X < m.w-len(m.searchCount()) {
		m.liveSelection = ""
		m.searching = true
		return m, m.search.Focus()
	}
	if event.Button == tea.MouseButtonLeft && m.liveRows() > 0 && event.Y == m.headerRows()+2 {
		_, chips := m.liveChips(m.liveCounts())
		for _, chip := range chips {
			if event.X >= chip.from && event.X < chip.to {
				m.liveFiltered = !(m.liveFiltered && m.liveFilter == chip.state)
				m.liveFilter = chip.state
				m.lastMouseKey = ""
				keep := m.selectedKey()
				m.refilter()
				m.selectKey(keep)
				return m, nil
			}
		}
	}
	if event.Button == tea.MouseButtonLeft {
		if index := event.Y - m.headerRows() - 3; index >= 0 && index < m.liveRows()-1 {
			keys := m.liveDisplayKeys()
			if index < len(keys) {
				return m.openLiveChat(keys[index])
			}
		}
	}
	if event.Y < top || event.Y >= bottom {
		return m, nil
	}
	if m.sidePreview() && event.X >= m.listWidth() {
		m.previewDrag = event.Button == tea.MouseButtonLeft && event.X == m.listWidth()
		return m, nil
	}
	if event.Button != tea.MouseButtonLeft && event.Button != tea.MouseButtonRight {
		return m, nil
	}
	m.liveSelection = ""
	index := m.offset + event.Y - top
	if index >= len(m.rows) {
		return m, nil
	}
	wasSelected := index == m.cursor
	m.cursor = index
	m.searching = false
	m.search.Blur()
	if group, ok := m.onGroup(); ok {
		m.lastMouseKey = ""
		if event.Button == tea.MouseButtonLeft {
			m.fold(group, !m.folded[group])
		}
		return m, nil
	}
	key := m.selectedKey()
	if event.Button == tea.MouseButtonRight {
		m.menu, m.menuCursor, m.chatMenu = true, 0, true
		m.lastMouseKey = ""
		return m, nil
	}
	now := time.Now()
	double := wasSelected && key == m.lastMouseKey && now.Sub(m.lastMouseTime) <= 420*time.Millisecond
	m.lastMouseKey, m.lastMouseTime = key, now
	m.previewOn, m.previewHidden = true, false
	m.clamp()
	if double {
		m.lastMouseKey = ""
		return m.open(beside())
	}
	return m, nil
}

type wheelClick struct {
	afterWheel bool
	pending    bool
	x, y       int
}

func (w *wheelClick) normalize(event tea.MouseEvent) (tea.MouseEvent, bool) {
	if event.IsWheel() {
		*w = wheelClick{afterWheel: true}
		return event, true
	}
	// Windows console input can report a buttonless press after a wheel event.
	if w.afterWheel && event.Action == tea.MouseActionPress {
		*w = wheelClick{pending: event.Button == tea.MouseButtonNone, x: event.X, y: event.Y}
		return event, !w.pending
	}
	if w.afterWheel && event.Action == tea.MouseActionRelease {
		*w = wheelClick{}
		if event.Button == tea.MouseButtonLeft || event.Button == tea.MouseButtonRight {
			event.Action = tea.MouseActionPress
		}
		return event, true
	}
	if w.pending && event.Action != tea.MouseActionMotion {
		if event.Action == tea.MouseActionRelease && event.X == w.x && event.Y == w.y &&
			(event.Button == tea.MouseButtonLeft || event.Button == tea.MouseButtonRight) {
			event.Action = tea.MouseActionPress
		}
		*w = wheelClick{}
	}
	return event, true
}

func (m Model) mouseMenu(event tea.MouseEvent) (tea.Model, tea.Cmd) {
	m.resizeDrawer(event)
	if event.Button == tea.MouseButtonWheelUp {
		return m.updateMenu(tea.KeyMsg{Type: tea.KeyUp})
	}
	if event.Button == tea.MouseButtonWheelDown {
		return m.updateMenu(tea.KeyMsg{Type: tea.KeyDown})
	}
	if event.Button != tea.MouseButtonLeft || event.Action != tea.MouseActionPress ||
		m.draggingMenu || m.menuMotion.active {
		return m, nil
	}
	width := m.menuWidth()
	y, height := event.Y-m.headerRows(), max(8, m.h-m.headerRows())
	if width > 0 {
		if event.X < m.w-width {
			m.menu = false
			return m, nil
		}
		top, bottom := m.drawerRows(strings.Count(m.viewScreen(), "\n") + 1)
		y, height = event.Y-top, bottom-top
		width -= 2
	} else {
		width = m.w - 1
	}
	rows := m.menuRows(width, height)
	if y >= 0 && y < len(rows) && rows[y].item >= 0 {
		m.menuCursor = rows[y].item
		return m.updateMenu(tea.KeyMsg{Type: tea.KeyEnter})
	}
	return m, nil
}
