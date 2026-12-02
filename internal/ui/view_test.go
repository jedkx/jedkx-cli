package ui

import (
	"github.com/jedkx/jedkx-cli/internal/nox"
	"slices"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/jedkx/jedkx-cli/internal/catalog"
	"github.com/jedkx/jedkx-cli/internal/config"
	"github.com/jedkx/jedkx-cli/internal/library"
	"github.com/jedkx/jedkx-cli/internal/meta"
	"github.com/jedkx/jedkx-cli/internal/plugins"
	"github.com/jedkx/jedkx-cli/internal/source"
)

func fakeResult() catalog.Result {
	now := time.Now()
	return catalog.Result{
		Tools: []string{"claude", "codex"},
		Items: []catalog.Item{
			{Session: source.Session{Tool: "claude", ID: "b7f5b17b-0000", Title: "Compare test and prod config", CWD: `C:\dev\shop`, Updated: now}},
			{Session: source.Session{Tool: "codex", ID: "01a17234-0000", Title: "Script task", CWD: `C:\proj`, Branch: "dev", Updated: now.Add(-time.Hour)}, Entry: meta.Entry{Pinned: true}},
		},
	}
}

// Every line must fit the terminal at any size — no wrapping, no overflow.
func TestViewFits(t *testing.T) {
	for _, size := range [][2]int{{220, 60}, {140, 40}, {100, 30}, {80, 20}, {50, 12}, {40, 30}, {30, 8}, {24, 30}, {18, 12}} {
		var m tea.Model = New(config.Default())
		m, _ = m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m, _ = m.Update(loadedMsg(fakeResult()))
		out := m.View()
		lines := strings.Split(out, "\n")
		for i, l := range lines {
			if w := ansi.StringWidth(l); w > size[0] {
				t.Errorf("%dx%d line %d is %d wide: %q", size[0], size[1], i, w, ansi.Strip(l))
			}
		}
		if s := ansi.Strip(out); !strings.Contains(s, "Compare") && !strings.Contains(s, "Script") {
			t.Errorf("%dx%d: session missing:\n%s", size[0], size[1], s)
		}
	}
}

func TestLiveSessionsKeepChatsVisibleWithoutTimers(t *testing.T) {
	m := New(config.Default())
	m.cfg.Animation = true
	m.w, m.h = 82, 28
	next, _ := m.Update(loadedMsg(fakeResult()))
	m = next.(Model)
	key := m.res.Items[0].Key()
	m.updateLiveSnapshot(liveSnapshot{chats: map[string]liveChat{
		key: {state: liveBusy, tool: "Bash"}, "claude:question": {state: liveWaiting, name: "Confirm changes"},
	}})
	out := ansi.Strip(m.View())
	for _, want := range []string{"◉ Live", "Working 1", "Waiting 1", "Bash", "Confirm changes"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in the live view", want)
		}
	}
	m.updateLiveSnapshot(liveSnapshot{chats: map[string]liveChat{key: {state: liveIdle}}})
	for key := range m.liveFlash {
		m.liveFlash[key] = time.Now().Add(-time.Second)
	}
	next, _ = m.Update(liveFlashEnd{})
	m = next.(Model)
	if len(m.liveFlash) != 0 || !strings.Contains(ansi.Strip(m.View()), "Ready 1") {
		t.Fatal("a finished turn should display Ready and drop its highlight")
	}
}

func TestSettingsColorPersists(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	m, _ := New(config.Default()).updateKeys(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(",")})
	m, _ = m.(Model).updateSettings(tea.KeyMsg{Type: tea.KeyEnter})
	m, _ = m.(Model).updateSettings(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("#xyzzzz")})
	m, _ = m.(Model).updateSettings(tea.KeyMsg{Type: tea.KeyEnter})
	if cfg := config.Load(); cfg.AccentColor != config.DefaultAccentColor || !m.(Model).settings.editing {
		t.Fatal("invalid color was saved or closed the editor")
	}
	edit := m.(Model)
	edit.settings.input.SetValue("#3388FF")
	m, _ = edit.updateSettings(tea.KeyMsg{Type: tea.KeyEnter})
	if config.Load().AccentColor != "#3388ff" || m.(Model).cfg.AccentColor != "#3388ff" {
		t.Fatal("valid color was not saved and applied")
	}
	edit = m.(Model)
	edit.settings.claudeColors = true
	edit.settings.cursor = 2 // user message background
	edit.settings.input.SetValue("#192738")
	edit.settings.editing = true
	m, _ = edit.updateSettings(tea.KeyMsg{Type: tea.KeyEnter})
	if config.Load().ClaudeColors["userMessageBackground"] != "#192738" {
		t.Fatal("Claude message background did not save as a separate override")
	}
	m, _ = m.(Model).updateSettings(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	if len(config.Load().ClaudeColors) != 0 || config.Load().AccentColor != "#3388ff" {
		t.Fatal("reset did not remove just the Claude override")
	}
}

func TestMenuDrawerAnimatesAtWideWidths(t *testing.T) {
	m := New(config.Default())
	m.cfg.Animation = true
	m.w, m.h = 100, 32
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})
	m = next.(Model)
	first := m.drawerWidth(m.menuWidth())
	if !m.menu || !m.menuMotion.active || first <= 0 || first >= m.menuWidth() {
		t.Fatal("opening the menu did not start a partial drawer")
	}
	for m.menuMotion.active {
		prior := m.drawerWidth(m.menuWidth())
		next, _ = m.Update(drawerTick(m.menuMotion.rev))
		m = next.(Model)
		if m.drawerWidth(m.menuWidth()) < prior {
			t.Fatal("the drawer shrank while opening")
		}
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.menu || !m.menuMotion.active {
		t.Fatal("Escape did not start the closing transition")
	}
	for m.menuMotion.active {
		next, _ = m.Update(drawerTick(m.menuMotion.rev))
		m = next.(Model)
	}
	if strings.Contains(ansi.Strip(m.View()), "Actions") {
		t.Fatal("closed drawer is still visible")
	}
	m.cfg.Animation = false
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("m")})
	m = next.(Model)
	if !m.menu || m.menuMotion.active || !strings.Contains(ansi.Strip(m.View()), "Actions") {
		t.Fatal("reduced-motion drawer did not open immediately")
	}
}

func TestDrawerTracksTheMouseOnlyAfterPressingDivider(t *testing.T) {
	m := New(config.Default())
	m.w, m.h, m.menu = 110, 30, true
	y, _ := m.drawerRows(m.h)
	x := m.w - m.menuWidth()
	m.resizeDrawer(tea.MouseEvent{X: x + 3, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m.resizeDrawer(tea.MouseEvent{X: 75, Y: y, Action: tea.MouseActionMotion})
	if m.menuColumns != 0 {
		t.Fatal("clicking inside the drawer started resizing")
	}
	m.resizeDrawer(tea.MouseEvent{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m.resizeDrawer(tea.MouseEvent{X: 75, Y: y, Action: tea.MouseActionMotion})
	m.resizeDrawer(tea.MouseEvent{X: 75, Y: y, Action: tea.MouseActionRelease})
	m.resizeDrawer(tea.MouseEvent{X: 90, Y: y, Action: tea.MouseActionMotion})
	if m.draggingMenu || m.menuWidth() != 35 {
		t.Fatalf("expected drawer width 35 at release, got %d", m.menuWidth())
	}
}

func TestThemePickerPersistsPaletteAndOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	m := New(config.Default())
	m.w, m.h = 90, 20
	m = m.openSettings()
	m.settings.cursor = themeSetting
	next, _ := m.updateSettings(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	picker := ansi.Strip(m.View())
	if !strings.Contains(picker, "Classic Cyan") || !strings.Contains(picker, "Classic Violet") ||
		!strings.Contains(picker, "Classic Amber") || strings.Contains(picker, "Claude Dark") {
		t.Fatalf("unexpected picker entries: %s", picker)
	}
	m = m.updateThemePicker(tea.KeyMsg{Type: tea.KeyEnter})
	cfg := config.Load()
	if cfg.Theme != "jedkx-classic" || cfg.AccentColor != config.DefaultAccentColor {
		t.Fatalf("Classic was not selected by default: %+v", cfg)
	}
	selectTheme := func(id string) {
		index := slices.IndexFunc(config.Palettes(), func(p config.Palette) bool { return p.ID == id })
		if index < 0 {
			t.Fatalf("palette %s is missing", id)
		}
		m.settings.themePicker, m.settings.cursor = true, index
		m = m.updateThemePicker(tea.KeyMsg{Type: tea.KeyEnter})
	}
	selectTheme("classic-cyan")
	cfg = config.Load()
	if cfg.Theme != "classic-cyan" || cfg.AccentColor != "#56dfff" || cfg.Palette().Background != "#020202" {
		t.Fatalf("Classic Cyan did not use the shared black palette: %+v", cfg)
	}
	selectTheme("jedkx")
	cfg = config.Load()
	if cfg.Theme != "jedkx" || cfg.AccentColor != "#55e6c1" {
		t.Fatalf("jedkx did not supply the inherited accent: %+v", cfg)
	}
	cfg.AccentColor = "#3388ff"
	cfg.ClaudeColors = map[string]string{"bashMessageBackgroundColor": "#181020"}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	selectTheme("classic-violet")
	cfg = config.Load()
	if cfg.Theme != "classic-violet" || m.cfg.Theme != cfg.Theme ||
		cfg.AccentColor != "#3388ff" || cfg.ClaudeColors["bashMessageBackgroundColor"] != "#181020" {
		t.Fatalf("switching themes lost a personal color: %+v", cfg)
	}
}

func TestReaderScrollAndMessageNavigation(t *testing.T) {
	m := New(config.Default())
	m.w, m.h = 24, 9
	item := fakeResult().Items[0]
	m.reader = messageReader{request: &item, loading: true}
	code := "Results:\n\n```go\n    first()\n    second()\n    third()\n```\n\nAfter the code."
	next, _ := m.Update(readerLoadedMsg{&item, []source.Turn{{User: true, Text: "Question"}, {Text: code}}, nil})
	view := ansi.Strip(next.View())
	if !strings.Contains(view, "message 2 / 2") || !strings.Contains(view, "     first()") {
		t.Fatalf("last message should preserve code indentation:\n%s", view)
	}
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if view := ansi.Strip(next.View()); !strings.Contains(view, "After the code.") {
		t.Fatalf("end did not reach the end of the message:\n%s", view)
	}
	for _, line := range strings.Split(next.View(), "\n") {
		if ansi.StringWidth(line) > m.w {
			t.Fatalf("line exceeds reader width: %q", line)
		}
	}
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if view := ansi.Strip(next.View()); !strings.Contains(view, "Question") || !strings.Contains(view, "message 1 / 2") {
		t.Fatalf("previous message missing:\n%s", view)
	}
}

func TestArchiveFilter(t *testing.T) {
	var m tea.Model = New(config.Default())
	res := fakeResult()
	res.Items[0].Archived = true
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m, _ = m.Update(loadedMsg(res))
	if got := len(m.(Model).view); got != 1 {
		t.Fatalf("archived must be hidden, view has %d", got)
	}
	m, _ = m.(Model).setTab(archivedTab)
	if got := len(m.(Model).view); got != 1 || m.(Model).res.Items[m.(Model).view[0]].ID != "b7f5b17b-0000" {
		t.Fatal("the archived tab must show only archived")
	}
	// shortcuts ignore case: H is h (fold), not a hidden mode
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("Z")})
	if !m.(Model).folded[m.(Model).rows[0].group] {
		t.Fatal("Z must work like z")
	}
}

// Nox follows the portfolio's scheduler: rest 2.2–4.6 s, blink; search after
// 6.5 s and sleep after 22 s without a key, one cue per 14 s; a key wakes it.
func TestNoxSchedule(t *testing.T) {
	for range 200 {
		if d := idleWait(); d < 2200*time.Millisecond || d > 4600*time.Millisecond {
			t.Fatalf("rest %v out of range", d)
		}
	}
	for _, c := range []struct {
		quiet, cool time.Duration
		want        *gesture
	}{
		{time.Second, time.Minute, &blink},
		{7 * time.Second, time.Minute, &search},
		{23 * time.Second, time.Minute, &sleepy},
		{time.Minute, 5 * time.Second, &blink}, // cooldown: only blinks
	} {
		if g, _ := nextGesture(c.quiet, c.cool); &g.steps[0] != &c.want.steps[0] {
			t.Errorf("quiet %v cool %v: wrong gesture", c.quiet, c.cool)
		}
	}
	for _, g := range []gesture{blink, search, sleepy, wake, notice, surprised} {
		for _, s := range g.steps {
			if s.d < 50*time.Millisecond || s.d > 1300*time.Millisecond {
				t.Fatalf("frame %v outside the sheet's durations", s.d)
			}
		}
	}
	// the blink never shuts both eyes at once (residentBlink)
	for _, s := range blink.steps {
		if strings.Join(s.lines, "") == strings.Join(nox.Pose(nox.EyeClosed, nox.EyeClosed, nox.MouthSmile), "") {
			t.Fatal("blink closed both eyes together")
		}
	}

	var tm tea.Model = New(config.Default())
	tm, _ = tm.Update(loadedMsg(fakeResult())) // while scanning Nox looks around instead
	tm, _ = tm.Update(sleepMsg{at: time.Now().Add(time.Second)})
	if !tm.(Model).asleep || strings.Join(tm.(Model).face(), "") != strings.Join(asleep, "") {
		t.Fatal("must sleep with eyes shut")
	}
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyDown})
	if tm.(Model).asleep {
		t.Fatal("a key must wake Nox")
	}
}

func TestDeleteNeedsYes(t *testing.T) {
	var m tea.Model = New(config.Default())
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m, _ = m.Update(loadedMsg(fakeResult()))
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	if !m.(Model).deleting {
		t.Fatal("d must ask first")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	if m.(Model).deleting || m.(Model).status != "kept" {
		t.Fatal("n must keep the session")
	}
}

func TestGroupsFold(t *testing.T) {
	var m tea.Model = New(config.Default())
	m, _ = m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m, _ = m.Update(loadedMsg(fakeResult()))
	// pinned codex + workspace claude → 2 headers + 2 sessions
	if got := len(m.(Model).rows); got != 4 {
		t.Fatalf("rows = %d, want 4", got)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")})
	if got := len(m.(Model).rows); got != 2 {
		t.Fatalf("z must fold all, rows = %d", got)
	}
	if _, ok := m.(Model).selected(); ok {
		t.Fatal("cursor should sit on a header after folding")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if got := len(m.(Model).rows); got != 3 {
		t.Fatalf("enter on a header must unfold it, rows = %d", got)
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("v")})
	if got := len(m.(Model).rows); got != 2 {
		t.Fatalf("v must flatten, rows = %d", got)
	}
}

// Help and footer must fit any width too; the footer always offers "? keys".
func TestHelpAndHintsFit(t *testing.T) {
	for _, w := range []int{18, 24, 40, 80, 160} {
		var m tea.Model = New(config.Default())
		m, _ = m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		m, _ = m.Update(loadedMsg(fakeResult()))
		foot := ansi.Strip(m.(Model).footer())
		if !strings.Contains(foot, "?") {
			t.Errorf("w=%d footer lost the help key: %q", w, foot)
		}
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
		for i, l := range strings.Split(m.View(), "\n") {
			if ansi.StringWidth(l) > w {
				t.Errorf("w=%d help line %d too wide: %q", w, i, ansi.Strip(l))
			}
		}
	}
}

func TestLibraryFits(t *testing.T) {
	for _, w := range []int{18, 40, 80, 160} {
		m := New(config.Default())
		m.w, m.h, m.lib = w, 30, true
		m.libItems = []library.Entry{{Kind: "instructions", Tool: "claude", Scope: "global", Name: strings.Repeat("long-name-", 8), Desc: strings.Repeat("words ", 40), Path: `C:\x\CLAUDE.md`}}
		for i, l := range strings.Split(m.View(), "\n") {
			if ansi.StringWidth(l) > w {
				t.Errorf("w=%d library line %d too wide: %q", w, i, ansi.Strip(l))
			}
		}
	}
}

func TestMenuAndPluginsFit(t *testing.T) {
	for _, w := range []int{18, 40, 80, 160} {
		m := New(config.Default())
		m.w, m.h = w, 30
		m.menu = true
		check := func(what string) {
			for i, l := range strings.Split(m.View(), "\n") {
				if ansi.StringWidth(l) > w {
					t.Errorf("w=%d %s line %d too wide: %q", w, what, i, ansi.Strip(l))
				}
			}
		}
		check("menu")
		m.menu, m.plug, m.plugLoaded = false, true, true
		m.plugItems = []plugins.Entry{{Kind: "plugin", Name: strings.Repeat("long-plugin-", 6), Version: "1.0", Scope: "user"}, {Kind: "mcp", Name: "x", Detail: strings.Repeat("npx thing ", 10), Enabled: true}}
		check("plugins")
		m.plugAsk = true
		check("plugins ask")
	}
}

func TestSelectFolderAndAll(t *testing.T) {
	var tm tea.Model = New(config.Default())
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tm, _ = tm.Update(loadedMsg(fakeResult()))
	m := tm.(Model)
	m.cursor = 0 // first group header
	g, ok := m.onGroup()
	if !ok {
		t.Fatal("expected a header at row 0")
	}
	m.toggleMark()
	if len(m.markedKeys()) != len(m.groupKeys(g)) || len(m.markedKeys()) == 0 {
		t.Fatalf("header x must select the folder: %d of %d", len(m.markedKeys()), len(m.groupKeys(g)))
	}
	m.markAll()
	if len(m.markedKeys()) != len(m.view) {
		t.Fatal("X must select everything in view")
	}
	m.markAll()
	if len(m.markedKeys()) != 0 {
		t.Fatal("X again must clear")
	}
}

func TestTabsReachLibrary(t *testing.T) {
	var tm tea.Model = New(config.Default())
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	tm, _ = tm.Update(loadedMsg(fakeResult()))
	tab := tea.KeyMsg{Type: tea.KeyTab}
	for range 3 {
		tm, _ = tm.Update(tab)
	}
	if !tm.(Model).archived {
		t.Fatal("4th tab must be archived")
	}
	tm, _ = tm.Update(tab)
	m := tm.(Model)
	if !m.lib || m.archived {
		t.Fatal("5th tab must be the library")
	}
	m.libItems = []library.Entry{{Kind: "skill", Name: "a"}, {Kind: "instructions", Name: "CLAUDE"}}
	if len(m.libShown()) != 2 {
		t.Fatal("the library shows skills and md files together")
	}
	tm, _ = m.Update(tab)
	if tm.(Model).lib || tm.(Model).archived || tm.(Model).tool != 0 {
		t.Fatal("tab after the library goes back to all chats")
	}
}

func TestStatusFades(t *testing.T) {
	var tm tea.Model = New(config.Default())
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
	tm, _ = tm.Update(loadedMsg(fakeResult()))
	tm, _ = tm.Update(exportedMsg{path: "x.md"})
	m := tm.(Model)
	if m.status == "" || len(m.events) != 1 {
		t.Fatal("status and one event expected")
	}
	tm, _ = m.Update(statusClearMsg{m.statusSeq - 1})
	if tm.(Model).statusFaded {
		t.Fatal("an old timer must not fade a newer message")
	}
	tm, _ = tm.Update(statusClearMsg{m.statusSeq})
	if mm := tm.(Model); !mm.statusFaded || mm.status == "" {
		t.Fatal("the message must fade, not vanish")
	}
	if !strings.Contains(ansi.Strip(tm.View()), m.status) {
		t.Fatal("status missing from the workspace header")
	}
	tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
	if !strings.Contains(tm.(Model).View(), "notifications") {
		t.Fatal("! must show the history")
	}
}

// On a folder header the bottom shows the folder, never an empty preview.
func TestFolderInfoOnHeader(t *testing.T) {
	var tm tea.Model = New(config.Default())
	tm, _ = tm.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tm, _ = tm.Update(loadedMsg(fakeResult()))
	m := tm.(Model)
	m.previewOn, m.cursor = true, 0
	out := ansi.Strip(m.View())
	if strings.Contains(out, "no messages to show") || !strings.Contains(out, "1 chat") {
		t.Fatalf("folder header must show the folder:\n%s", out)
	}
}

func TestTabNavigationInWideAndNarrowPanes(t *testing.T) {
	for _, w := range []int{18, 30, 45, 80, 120} {
		var current tea.Model = New(config.Default())
		current, _ = current.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		current, _ = current.Update(loadedMsg(fakeResult()))
		m := current.(Model)
		m.plugLoaded = true
		strip, hits := m.tabStrip()
		if len(hits) != len(tabNames) || ansi.StringWidth(strip) != w {
			t.Fatalf("width %d: tab strip %q, got %d hit regions", w, ansi.Strip(strip), len(hits))
		}
		for _, want := range []int{1, 2, 3, 4, 5, 0} {
			m = current.(Model)
			click := tea.MouseMsg{X: hits[want].from, Y: m.headerRows(), Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
			current, _ = m.Update(click)
			if got := current.(Model).tabIndex(); got != want {
				t.Fatalf("width %d: clicked tab %d, got %d", w, want, got)
			}
		}
		m = current.(Model)
		m.search.SetValue("claude codex archived")
		m.searching = true
		_ = m.search.Focus()
		current, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m = current.(Model)
		if m.tabIndex() != 1 || m.searching || m.search.Focused() || m.search.Value() != "claude codex archived" {
			t.Fatalf("width %d: Tab did not switch cleanly from search", w)
		}
		current, _ = m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
		if current.(Model).tabIndex() != 0 {
			t.Fatalf("width %d: Shift+Tab did not return to all chats", w)
		}
	}
}

func TestTokStyleByContext(t *testing.T) {
	if defaultStyles.tokStyle(tokCount{Ctx: 50_000}).Render("x") != defaultStyles.sRule.Render("x") {
		t.Error("a quarter full stays faint")
	}
	if defaultStyles.tokStyle(tokCount{Ctx: 170_000}).Render("x") != defaultStyles.sCtxFull.Render("x") {
		t.Error("85 % of 200k is near compact")
	}
	if defaultStyles.tokStyle(tokCount{Ctx: 300_000}).Render("x") != defaultStyles.sRule.Render("x") {
		t.Error("300k is 30 % of a 1M window")
	}
}
