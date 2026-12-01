package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/jedkx/jedkx-cli/internal/config"
)

type paletteStyles struct {
	sText, sMuted, sDim, sAccent, sBold    lipgloss.Style
	sOK, sWarn, sNox, sNeon, sTitle, sRule lipgloss.Style
	sCtxHalf, sCtxFull                     lipgloss.Style
	cSelect, cSearch                       lipgloss.Color
	toolStyle                              map[string]lipgloss.Style
}

func stylesFor(p config.Palette) paletteStyles {
	fg := func(color string) lipgloss.Style { return lipgloss.NewStyle().Foreground(lipgloss.Color(color)) }
	text, muted, success := fg(p.Text), fg(p.Muted), fg(p.Success)
	rule, nox, title := p.Border, p.Text, p.Text
	if p.Divider != "" {
		rule = p.Divider
	}
	selectFill, searchFill := p.Selection, p.Code
	contextWarning, contextFull := p.Warning, p.Error
	if p.ID == "jedkx" {
		rule, nox, title = "#313742", "#e8e8eb", "#e2e2e2"
		selectFill, searchFill = "#1d383b", "#222b36"
		contextWarning, contextFull = "#6b5a2a", "#7a2a2a"
	}
	return paletteStyles{
		sText: text, sMuted: muted, sDim: fg(p.Dim), sAccent: fg(p.Accent), sBold: text.Bold(true),
		sOK: success, sWarn: fg(p.Warning), sNox: fg(nox), sNeon: success, sTitle: fg(title), sRule: fg(rule),
		sCtxHalf: fg(contextWarning), sCtxFull: fg(contextFull),
		cSelect: lipgloss.Color(selectFill), cSearch: lipgloss.Color(searchFill),
		toolStyle: map[string]lipgloss.Style{"claude": text, "codex": muted},
	}
}

// The command-line banners outside the Model use the stock palette.
var defaultStyles = stylesFor(config.Default().Palette())

func (m Model) accent() lipgloss.Style {
	if m.cfg.AccentColor == "" {
		return m.styles.sAccent
	}
	return m.styles.sAccent.Foreground(lipgloss.Color(m.cfg.AccentColor))
}

// applyCanvas paints alternate presets immediately, including on a terminal
// whose profile still has the previous background. Each inner reset resumes
// the canvas color, while explicit selection and preview panels keep theirs.
func (m Model) applyCanvas(view string) string {
	palette := m.cfg.Palette()
	if view == "" {
		return view
	}
	styled := lipgloss.NewStyle().Background(lipgloss.Color(palette.Background)).Render(" ")
	prefix, _, _ := strings.Cut(styled, " ")
	if prefix == "" {
		return view
	}
	const reset = "\x1b[0m"
	restore := strings.NewReplacer(reset, reset+prefix, "\x1b[m", reset+prefix)
	lines := strings.Split(view, "\n")
	for i, line := range lines {
		lines[i] = prefix + restore.Replace(padRight(line, m.w)) + reset
	}
	return strings.Join(lines, "\n")
}

// toolGlyph marks the tool at a glance: a filled diamond for Claude Code, an
// outlined one for Codex.
var toolGlyph = map[string]string{"claude": "◆", "codex": "◇"}

// toolGlyphOf is the tool's diamond in its colour.
func (m Model) toolGlyphOf(t string) string {
	st, ok := m.styles.toolStyle[t]
	if !ok {
		st = m.styles.sMuted
	}
	g := toolGlyph[t]
	if g == "" {
		g = "·"
	}
	return st.Render(g)
}
