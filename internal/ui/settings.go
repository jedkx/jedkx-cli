package ui

import (
	"errors"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/jedkx/jedkx-cli/internal/config"
	"github.com/jedkx/jedkx-cli/internal/setup"
)

type settingsScreen struct {
	open, editing, claudeColors, themePicker bool
	cursor                                   int
	input                                    textinput.Model
	message                                  string
}

var settingLabels = [...]string{
	"jedkx accent (app and installed Claude theme)",
	"Claude finished tab color (Windows Terminal)",
	"Claude tab title and status",
	"Claude Code colors",
	"Theme",
	"Claude working animation",
}

const (
	themeSetting     = 4
	animationSetting = 5
)

var claudeColorSettings = [...]struct{ token, label string }{
	{"claude", "Claude accent"},
	{"text", "Message text"},
	{"userMessageBackground", "Your message background"},
	{"userMessageBackgroundHover", "Your message hover (fullscreen)"},
	{"bashMessageBackgroundColor", "Command output background"},
	{"memoryBackgroundColor", "Reply background"},
	{"bashBorder", "Reply and command border"},
	{"selectionBg", "Text selection (fullscreen)"},
	{"promptBorder", "Prompt border"},
	{"subtle", "Dividers and subtle text"},
	{"error", "Errors"},
	{"diffAdded", "Diff additions"},
	{"diffRemoved", "Diff deletions"},
}

func (m Model) openSettings() Model {
	m.settings = settingsScreen{open: true}
	return m
}

func (m Model) updateSettings(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := &m.settings
	if k.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if s.themePicker {
		return m.updateThemePicker(k), nil
	}
	if s.editing {
		switch k.String() {
		case "esc":
			s.editing, s.message = false, ""
			return m, nil
		case "enter":
			color := strings.ToLower(strings.TrimSpace(s.input.Value()))
			if !config.ValidColor(color) {
				s.message = "Enter a color like #ff3333"
				return m, nil
			}
			return m.saveSetting(color), nil
		}
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(k)
		return m, cmd
	}
	count := len(settingLabels)
	if s.claudeColors {
		count = len(claudeColorSettings)
	}
	switch k.String() {
	case "esc", ",", "q":
		if s.claudeColors {
			s.claudeColors, s.cursor, s.message = false, 3, ""
			return m, nil
		}
		s.open = false
	case "up":
		s.cursor = (s.cursor + count - 1) % count
	case "down", "tab":
		s.cursor = (s.cursor + 1) % count
	case "enter":
		if !s.claudeColors {
			switch s.cursor {
			case 2, animationSetting:
				return m.saveSetting(""), nil
			case 3:
				s.claudeColors, s.cursor, s.message = true, 0, ""
				return m, nil
			case themeSetting:
				s.themePicker, s.message = true, ""
				for i, palette := range config.Palettes() {
					if palette.ID == m.cfg.Palette().ID {
						s.cursor = i
						break
					}
				}
				return m, nil
			}
		}
		s.input = textinput.New()
		s.input.Width = 10
		s.input.Cursor.Style = m.accent()
		s.input.Placeholder = m.settingValues()[s.cursor]
		s.editing, s.message = true, ""
		return m, s.input.Focus()
	case "r":
		if s.claudeColors {
			return m.saveSetting(""), nil
		}
		defaults := config.Default()
		switch s.cursor {
		case 0:
			return m.saveSetting(m.cfg.Palette().Accent), nil
		case 1:
			return m.saveSetting(defaults.DoneColor), nil
		case 2:
			if m.cfg.FixedClaudeTitle {
				return m.saveSetting(""), nil
			}
		}
	}
	return m, nil
}

func (m Model) saveSetting(color string) Model {
	cfg := config.Load()
	s := &m.settings
	if s.claudeColors {
		token := claudeColorSettings[s.cursor].token
		if color == "" {
			delete(cfg.ClaudeColors, token)
		} else {
			if cfg.ClaudeColors == nil {
				cfg.ClaudeColors = make(map[string]string)
			}
			cfg.ClaudeColors[token] = color
		}
	} else {
		switch s.cursor {
		case 0:
			cfg.AccentColor = color
		case 1:
			cfg.DoneColor = color
		case 2:
			cfg.FixedClaudeTitle = !m.cfg.FixedClaudeTitle
		case animationSetting: // the next one in the list
			for i, a := range config.Animations {
				if a == cfg.WorkingAnimation() {
					cfg.ClaudeAnimation = config.Animations[(i+1)%len(config.Animations)]
					break
				}
			}
		}
	}
	if err := config.Save(cfg); err != nil {
		m.settings.message = "Could not save: " + err.Error()
		return m
	}
	m.cfg.AccentColor, m.cfg.DoneColor, m.cfg.FixedClaudeTitle = cfg.AccentColor, cfg.DoneColor, cfg.FixedClaudeTitle
	m.cfg.ClaudeAnimation = cfg.ClaudeAnimation
	m.cfg.ClaudeColors = cfg.ClaudeColors
	m.search.Cursor.Style, m.rename.Cursor.Style = m.accent(), m.accent()
	m.settings.editing = false
	m.settings.message = "Saved"
	if s.claudeColors || s.cursor == 0 {
		err := setup.RefreshClaudeTheme()
		if !s.claudeColors {
			err = errors.Join(err, setup.RefreshTerminalProfile())
		}
		if err != nil {
			m.settings.message = "Saved · theme refresh failed: " + err.Error()
		}
	}
	if !s.claudeColors && (s.cursor == 2 || s.cursor == animationSetting) {
		m.settings.message = "Saved · applies to new Claude tabs and panes"
	}
	return m
}

func (m Model) settingValues() []string {
	if m.settings.claudeColors {
		colors := setup.ClaudeThemeColors(m.cfg)
		values := make([]string, len(claudeColorSettings))
		for i, setting := range claudeColorSettings {
			values[i] = colors[setting.token]
			if values[i] == "" {
				values[i] = "Theme default"
			}
		}
		return values
	}
	title := "Claude status"
	if m.cfg.FixedClaudeTitle {
		title = "Fixed jedkx title"
	}
	return []string{m.cfg.AccentColor, m.cfg.DoneColor, title, "›", m.cfg.Palette().Name, animationNames[m.cfg.WorkingAnimation()]}
}

var animationNames = map[string]string{
	"shimmer":   "Shimmer · a light across \"working…\"",
	"pulse":     "Pulse · rolling bars",
	"wave":      "Wave · thin line",
	"equalizer": "Equalizer · bouncing bars",
	"off":       "Off",
}

func (m Model) settingsView() string {
	s := m.settings
	if s.themePicker {
		return m.themePickerView()
	}
	lines := []string{" " + m.styles.sBold.Render("Settings")}
	labels := settingLabels[:]
	if s.claudeColors {
		lines = []string{" " + m.styles.sBold.Render("Claude Code colors") + m.styles.sDim.Render("  ·  jedkx theme")}
		labels = make([]string, len(claudeColorSettings))
		for i, setting := range claudeColorSettings {
			labels[i] = setting.label
		}
	}
	values := m.settingValues()
	visible := max(1, m.h-3)
	start := max(0, s.cursor-visible+1)
	for i := start; i < min(len(labels), start+visible); i++ {
		prefix := "   "
		if i == s.cursor {
			prefix = m.accent().Render(" ▸ ")
		}
		value := values[i]
		if i == s.cursor && s.editing {
			value = s.input.View()
		} else if config.ValidColor(value) {
			value = lipgloss.NewStyle().Foreground(lipgloss.Color(value)).Render("●") + " " + value
		}
		row := prefix + m.styles.sBold.Render(labels[i]) + "  " + m.styles.sMuted.Render(value)
		if m.w >= 65 {
			row = prefix + m.styles.sBold.Render(padRight(labels[i], 46)) + "  " + m.styles.sMuted.Render(value)
		}
		lines = append(lines, row)
	}
	if s.message != "" {
		lines = append(lines, " "+m.styles.sMuted.Render(s.message))
	}
	hints := m.keys("↑ ↓", "select", "enter", "change", "r", "reset", "esc", "back")
	if s.editing {
		hints = m.keys("enter", "save", "esc", "cancel")
	}
	lines = append(lines, " "+hints)
	return m.fitScreen(lines)
}

func (m Model) updateThemePicker(k tea.KeyMsg) Model {
	s := &m.settings
	palettes := config.Palettes()
	switch k.String() {
	case "esc", ",", "q":
		s.themePicker, s.cursor, s.message = false, themeSetting, ""
	case "up", "k":
		s.cursor = (s.cursor + len(palettes) - 1) % len(palettes)
	case "down", "j", "tab":
		s.cursor = (s.cursor + 1) % len(palettes)
	case "enter":
		palette := palettes[min(s.cursor, len(palettes)-1)]
		cfg := config.Load()
		if cfg.AccentColor == cfg.Palette().Accent {
			cfg.AccentColor = palette.Accent
		}
		cfg.Theme = palette.ID
		if err := config.Save(cfg); err != nil {
			s.message = "Could not save: " + err.Error()
			return m
		}
		m.cfg = cfg
		m.styles = stylesFor(palette)
		m.search.PlaceholderStyle, m.search.TextStyle, m.rename.TextStyle = m.styles.sDim, m.styles.sText, m.styles.sText
		m.search.Cursor.Style, m.rename.Cursor.Style = m.accent(), m.accent()
		s.themePicker, s.cursor, s.message = false, themeSetting, "Applied · use a new Claude tab for the full theme"
		if err := errors.Join(setup.RefreshClaudeTheme(), setup.RefreshTerminalProfile()); err != nil {
			s.message = "Saved · theme refresh failed: " + err.Error()
		}
	}
	return m
}

func (m Model) themePickerView() string {
	s := m.settings
	palettes := config.Palettes()
	lines := []string{" " + m.styles.sBold.Render("Appearance") + "  " + m.styles.sDim.Render("Theme palettes")}
	visible := max(1, m.h-2)
	if s.message != "" {
		visible = max(1, visible-1)
	}
	start := min(max(0, s.cursor-visible+1), max(0, len(palettes)-visible))
	for i := start; i < min(len(palettes), start+visible); i++ {
		p := palettes[i]
		prefix, style := "   ", m.styles.sText
		if i == s.cursor {
			prefix, style = m.accent().Render(" ▸ "), m.styles.sBold
		}
		sample := lipgloss.NewStyle().Background(lipgloss.Color(p.Background))
		swatch := sample.Foreground(lipgloss.Color(p.Accent)).Render(" ●") +
			sample.Foreground(lipgloss.Color(p.ChartAccent)).Render(" ●") +
			sample.Foreground(lipgloss.Color(p.FlowchartAccent)).Render(" ● ")
		name := p.Name
		if m.cfg.Palette().ID == p.ID {
			name += " ✓"
		}
		lines = append(lines, prefix+swatch+" "+style.Render(padRight(name, 24))+" "+m.styles.sMuted.Render(p.Description))
	}
	if s.message != "" {
		lines = append(lines, " "+m.styles.sWarn.Render(s.message))
	}
	lines = append(lines, " "+m.keys("↑ ↓", "select", "enter", "apply", "esc", "back"))
	return m.fitScreen(lines)
}

func (m Model) mouseSettings(event tea.MouseEvent) (tea.Model, tea.Cmd) {
	switch event.Button {
	case tea.MouseButtonWheelUp:
		return m.updateSettings(tea.KeyMsg{Type: tea.KeyUp})
	case tea.MouseButtonWheelDown:
		return m.updateSettings(tea.KeyMsg{Type: tea.KeyDown})
	}
	if event.Action != tea.MouseActionPress || event.Button != tea.MouseButtonLeft || event.Y < 1 {
		return m, nil
	}
	count := len(settingLabels)
	visible := max(1, m.h-3)
	start := max(0, m.settings.cursor-visible+1)
	if m.settings.claudeColors {
		count = len(claudeColorSettings)
	}
	if m.settings.themePicker {
		count = len(config.Palettes())
		visible = max(1, m.h-2)
		if m.settings.message != "" {
			visible = max(1, visible-1)
		}
		start = min(max(0, m.settings.cursor-visible+1), max(0, count-visible))
	}
	index := start + event.Y - 1
	if event.Y <= visible && index < count {
		m.settings.cursor = index
		return m.updateSettings(tea.KeyMsg{Type: tea.KeyEnter})
	}
	return m, nil
}

func (m Model) fitScreen(lines []string) string {
	lines = lines[:min(len(lines), max(1, m.h))]
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.w, "…")
	}
	return strings.Join(lines, "\n")
}
