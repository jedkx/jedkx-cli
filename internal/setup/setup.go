// Package setup dresses Claude Code and Windows Terminal in the jedkx look — only
// when the user asks (install offers it, `jedkx-cli setup` runs it) — and puts
// everything back on `setup --undo` / uninstall.
//
//   - Claude Code: statusLine → jedkx-cli statusline, theme → custom:jedkx
//     (~/.claude/themes/jedkx.json). Previous values are saved and restored.
//   - Windows Terminal: a "jedkx" colour scheme + "jedkx-cli" profile through a
//     settings fragment (only that profile uses the jedkx colours); in WT's
//     settings.json only the window theme (grey tabs) changes. Old values are
//     saved and restored.
package setup

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/jedkx/jedkx-cli/internal/config"
	"github.com/jedkx/jedkx-cli/internal/paths"
)

// ProfileName is the Windows Terminal profile jedkx-cli adds.
const ProfileName = "jedkx-cli"

const progressSetting = "terminalProgressBarEnabled"

func claudeDir() string      { return filepath.Join(paths.Home(), ".claude") }
func claudeSettings() string { return filepath.Join(claudeDir(), "settings.json") }
func themeFile() string      { return filepath.Join(claudeDir(), "themes", "jedkx.json") }
func stateFile() string      { return filepath.Join(paths.ConfigDir(), "setup.json") }

// FragmentDir is where Windows Terminal picks up third-party settings fragments.
func FragmentDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return ""
	}
	return filepath.Join(base, "Microsoft", "Windows Terminal", "Fragments", "jedkx-cli")
}

// state remembers what Claude Code had before, so undo restores it exactly.
type state struct {
	Claude bool `json:"claude"`
	// Claude Code settings keys before / after setup ("null" = key did not exist).
	PrevClaude map[string]json.RawMessage `json:"prev_claude,omitempty"`
	OurClaude  map[string]json.RawMessage `json:"our_claude,omitempty"`
	Terminal   bool                       `json:"terminal"`
	// Windows Terminal keys per settings file before setup ("null" = unset), and ours.
	PrevWT map[string]map[string]json.RawMessage `json:"prev_wt,omitempty"`
	OurWT  map[string]json.RawMessage            `json:"our_wt,omitempty"`
}

func loadState() state {
	var s state
	if b, err := os.ReadFile(stateFile()); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func saveState(s state) error {
	if !s.Claude && !s.Terminal {
		err := os.Remove(stateFile())
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return config.WriteAtomic(stateFile(), b)
}

// ErrNoTerminal: no terminal jedkx-cli can dress here (only Windows Terminal is).
var ErrNoTerminal = errors.New("only Windows Terminal is configured automatically; other terminals keep their own colours")

// Applied reports what setup has changed on this machine.
func Applied() (claude, terminal bool) {
	s := loadState()
	return s.Claude, s.Terminal
}

// Parts are the pieces of the jedkx look the user picked.
type Parts struct{ Claude, Terminal bool }

// All is every part.
var All = Parts{Claude: true, Terminal: true}

// Apply runs the chosen parts; exe is the jedkx-cli binary that Claude and WT should call.
func Apply(exe string, p Parts, out io.Writer) error {
	var errC, errT error
	if p.Claude {
		errC = Claude(exe)
		report(out, "Claude Code", "theme, status line, spinner words, startup line  ("+claudeSettings()+")", errC)
	}
	if !p.Terminal {
		return errC
	}
	errT = Terminal(exe)
	if errors.Is(errT, ErrNoTerminal) {
		fmt.Fprintf(out, "  · %-12s skipped: %v\n", "Terminal", errT)
		errT = nil
	} else {
		report(out, "Terminal", "jedkx-cli profile in the jedkx colours, grey tabs  (Windows Terminal)", errT)
	}
	return errors.Join(errC, errT)
}

func report(out io.Writer, what, detail string, err error) {
	if err != nil {
		fmt.Fprintf(out, "  ! %-12s %v\n", what, err)
		return
	}
	fmt.Fprintf(out, "  ✓ %-12s %s\n", what, detail)
}

// Undo restores everything Apply changed. Safe to run when nothing was applied.
func Undo(out io.Writer) error { return UndoOnly(out, All) }

// UndoOnly puts back only the parts in p (setup --undo --only terminal).
func UndoOnly(out io.Writer, p Parts) error {
	s := loadState()
	var errs []error
	if s.Terminal && p.Terminal {
		if err := undoDefault(s); err != nil {
			// keep the scheme and the saved values: WT still points at "jedkx"
			errs = append(errs, err)
		} else if d := FragmentDir(); d != "" {
			if err := os.RemoveAll(d); err != nil {
				errs = append(errs, err)
			} else {
				s.Terminal = false
				fmt.Fprintln(out, "  ✓ Terminal     jedkx-cli profile removed, your default profile and theme back")
			}
		}
	}
	if s.Claude && p.Claude {
		if err := undoClaude(s); err != nil {
			errs = append(errs, err)
		} else {
			s.Claude = false
			fmt.Fprintln(out, "  ✓ Claude Code  previous status line and theme restored")
		}
	}
	errs = append(errs, saveState(s))
	return errors.Join(errs...)
}

// ---------------------------------------------------------------- Claude Code

// ClaudeThemeColors returns the token overrides for the installed Claude theme.
func ClaudeThemeColors(cfg config.Config) map[string]string {
	p := cfg.Palette()
	color := cfg.AccentColor
	if !config.ValidColor(color) {
		color = p.Accent
	}
	highlight := 255
	border := p.Dim
	if p.Light {
		highlight = 0
		border = p.Border
	}
	shimmer := mixAccent(color, highlight, 68)
	selection := p.Selection
	if color != p.Accent {
		selection = mixAccent(color, 255-highlight, 35)
	}
	if p.ID == "jedkx" {
		border = "#858b96"
		if color == p.Accent {
			shimmer = "#9af4dd"
		}
	}
	overrides := map[string]string{
		"claude": color, "claudeShimmer": shimmer,
		"text": p.Text, "inverseText": p.Background,
		"inactive": p.Muted, "inactiveShimmer": p.Text,
		"subtle": p.Muted, "suggestion": p.Text, "remember": p.Muted,
		"permission": color, "permissionShimmer": shimmer,
		"success": p.Success, "error": p.Error, "warning": p.Warning,
		"warningShimmer": mixAccent(p.Warning, highlight, 75), "merged": p.Muted,
		"promptBorder": border, "promptBorderShimmer": p.Muted,
		"planMode": p.Text, "autoAccept": color, "bashBorder": p.Border, "ide": p.Muted,
		"fastMode": color, "fastModeShimmer": shimmer,
		"userMessageBackground": p.Prompt, "userMessageBackgroundHover": p.PromptHover,
		"bashMessageBackgroundColor": p.Code, "memoryBackgroundColor": p.Reply,
		"selectionBg": selection, "composerSidebarBackground": p.Code,
		"briefLabelYou": p.Text, "briefLabelClaude": color,
		"rate_limit_fill": color, "rate_limit_empty": p.Border,
	}
	if p.Classic {
		overrides["inactive"], overrides["inactiveShimmer"] = p.Dim, "#9a9a9a"
		overrides["ide"] = "#9a9a9a"
		overrides["subtle"], overrides["promptBorder"], overrides["rate_limit_empty"] = "#2a2a2a", "#2a2a2a", "#2a2a2a"
		overrides["promptBorderShimmer"], overrides["warningShimmer"] = p.Border, "#ffc94d"
		if p.ID == "jedkx-classic" && color == p.Accent {
			for _, key := range []string{"claudeShimmer", "permissionShimmer", "fastModeShimmer"} {
				overrides[key] = "#cf3029"
			}
		}
	}
	for key, value := range cfg.ClaudeColors {
		if config.ValidColor(value) {
			overrides[key] = value
		}
	}
	return overrides
}

func claudeThemeJSON(cfg config.Config) []byte {
	base := "dark"
	palette := cfg.Palette()
	if palette.Light {
		base = "light"
	} else if palette.Classic {
		base = "dark-daltonized"
	}
	theme := map[string]any{"name": "jedkx", "base": base, "overrides": ClaudeThemeColors(cfg)}
	b, _ := json.MarshalIndent(theme, "", "  ")
	return append(b, '\n')
}

func mixAccent(color string, target, percent int) string {
	mix := func(channel string) int {
		v, _ := strconv.ParseUint(channel, 16, 8)
		return (int(v)*percent + target*(100-percent)) / 100
	}
	return fmt.Sprintf("#%02x%02x%02x", mix(color[1:3]), mix(color[3:5]), mix(color[5:7]))
}

// spinnerTips replace Claude's tips with jedkx-cli ones while it works.
var spinnerTips = []string{
	"jedkx-cli: enter opens a chat beside the list",
	"jedkx-cli: alt+shift+← → makes the list wider or narrower",
	"jedkx-cli: / searches every Claude and Codex chat",
	"jedkx-cli: ← closes a project group, z closes them all",
	"jedkx-cli: p pins a chat to the top",
	"jedkx-cli: closing the list closes the chats it opened",
}

// spinner words shown while Claude works — the portfolio's world (Nox, the
// receiver, the decrypt game) instead of the default verbs.
var spinnerVerbs = []string{
	"Nox is thinking", "Nox is chewing on it", "Decrypting", "Tuning the signal",
	"Following the signal", "Reading the fragments", "Scanning", "Routing",
}

// claudeKeys are the Claude Code settings jedkx-cli sets, for the given binary.
func claudeKeys(exe string) map[string]any {
	return map[string]any{
		// by absolute path, so it works in sessions started before PATH changed
		"statusLine":           map[string]string{"type": "command", "command": quote(exe) + " statusline"},
		"theme":                "custom:jedkx",
		"spinnerVerbs":         map[string]any{"mode": "replace", "verbs": spinnerVerbs},
		"companyAnnouncements": []string{"jedkx-cli · Nox is watching your sessions"},
		"spinnerTipsOverride":  map[string]any{"label": "jedkx-cli", "tips": spinnerTips, "excludeDefault": true},
	}
}

// restoreClaudeProgress releases the progress setting owned by older installs.
// Restore the original preference only if our old value is still in place.
func restoreClaudeProgress(obj *object, s *state) bool {
	ours, owned := s.OurClaude[progressSetting]
	if !owned {
		return false
	}
	current, exists := obj.get(progressSetting)
	changed := exists && sameJSON(current, ours)
	if changed {
		previous := s.PrevClaude[progressSetting]
		if len(previous) == 0 || string(previous) == "null" {
			obj.del(progressSetting)
		} else {
			obj.set(progressSetting, previous)
		}
	}
	delete(s.PrevClaude, progressSetting)
	delete(s.OurClaude, progressSetting)
	return changed
}

// Claude dresses Claude Code in the jedkx look: theme, status line, spinner words
// and a startup line. The user's previous values are saved once and restored by Undo.
func Claude(exe string) error {
	if _, err := os.Stat(claudeDir()); err != nil {
		return errors.New("Claude Code is not set up on this machine (~/.claude missing)")
	}
	obj, err := readObject(claudeSettings()) // read first: nothing is written if it cannot be parsed
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(themeFile()), 0o755); err != nil {
		return err
	}
	if err := config.WriteAtomic(themeFile(), claudeThemeJSON(config.Load())); err != nil {
		return err
	}
	s := loadState()
	restoreClaudeProgress(obj, &s)
	if s.PrevClaude == nil {
		s.PrevClaude = map[string]json.RawMessage{}
	}
	oldOurs := s.OurClaude
	s.OurClaude = map[string]json.RawMessage{}
	for k, v := range claudeKeys(exe) {
		cur, ok := obj.get(k)
		if !ok {
			cur = json.RawMessage("null")
		}
		// remember the user's value: the first time, and again whenever they
		// changed it since our last run (so undo gives back their latest choice)
		if _, seen := s.PrevClaude[k]; !seen || !sameJSON(cur, oldOurs[k]) {
			s.PrevClaude[k] = cur
		}
		ours, _ := json.Marshal(v)
		obj.set(k, ours)
		s.OurClaude[k] = ours
	}
	// hooks: our tab colour hook joins the user's hooks (and replaces other tab
	// colourers, which would paint over the grey tabs)
	if runtime.GOOS == "windows" {
		cur, ok := obj.get("hooks")
		if !ok {
			cur = json.RawMessage("null")
		}
		base := cur
		if prev, seen := s.PrevClaude["hooks"]; seen && sameJSON(cur, oldOurs["hooks"]) {
			base = prev // unchanged since our last run: rebuild from the user's own
		} else {
			s.PrevClaude["hooks"] = cur
		}
		ours := withTabHook(base, exe)
		obj.set("hooks", ours)
		s.OurClaude["hooks"] = ours
	}
	if err := writeObject(claudeSettings(), obj); err != nil {
		return err
	}
	s.Claude = true
	return saveState(s)
}

// withTabHook returns hooks with jedkx-cli's SessionStart tab-colour hook, and
// without other hooks that colour the tab (an earlier tab colourer, an older
// jedkx-cli path). Everything else in hooks stays as it is.
func withTabHook(hooks json.RawMessage, exe string) json.RawMessage {
	var all map[string]json.RawMessage
	_ = json.Unmarshal(hooks, &all)
	if all == nil { // no hooks yet ("null")
		all = map[string]json.RawMessage{}
	}
	// a chat starts or you send a message: the project's grey; it finishes: "done"
	for event, arg := range map[string]string{"SessionStart": "", "UserPromptSubmit": "", "Stop": " done"} {
		var groups []map[string]any
		_ = json.Unmarshal(all[event], &groups)
		keep := []map[string]any{}
		for _, g := range groups {
			list, _ := g["hooks"].([]any)
			var rest []any
			for _, h := range list {
				cmd, _ := h.(map[string]any)["command"].(string)
				if strings.Contains(cmd, "_tabcolor") || strings.Contains(strings.ToLower(cmd), "tabstate") {
					continue
				}
				rest = append(rest, h)
			}
			if len(rest) > 0 {
				g["hooks"] = rest
				keep = append(keep, g)
			}
		}
		keep = append(keep, map[string]any{"hooks": []any{map[string]any{
			"type": "command", "command": quote(exe) + " _tabcolor" + arg, "timeout": 5,
		}}})
		b, _ := json.Marshal(keep)
		all[event] = b
	}
	out, _ := json.Marshal(all)
	return out
}

func undoClaude(s state) error {
	obj, err := readObject(claudeSettings())
	if err != nil {
		return err
	}
	for k, prev := range s.PrevClaude {
		if cur, ok := obj.get(k); ok && !sameJSON(cur, s.OurClaude[k]) {
			continue // the user changed it since; leave their choice alone
		}
		if string(prev) == "null" {
			obj.del(k)
		} else {
			obj.set(k, prev)
		}
	}
	if _, err := os.Stat(claudeDir()); err != nil {
		return nil // Claude Code was removed meanwhile: do not recreate its folder
	}
	if err := writeObject(claudeSettings(), obj); err != nil {
		return err
	}
	if err := os.Remove(themeFile()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func quote(p string) string {
	p = filepath.ToSlash(p)
	if bytes.ContainsAny([]byte(p), " \t") {
		return `"` + p + `"`
	}
	return p
}

func sameJSON(a, b json.RawMessage) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	xb, _ := json.Marshal(x)
	yb, _ := json.Marshal(y)
	return bytes.Equal(xb, yb)
}

// ---------------------------------------------------------------- Windows Terminal

// Terminal installs the jedkx scheme and profile as a WT settings fragment.
func Terminal(_ string) error {
	if runtime.GOOS != "windows" {
		return ErrNoTerminal
	}
	dir := FragmentDir()
	if dir == "" {
		return errors.New("LOCALAPPDATA is not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := config.WriteAtomic(filepath.Join(dir, "jedkx-cli.json"), fragment()); err != nil {
		return err
	}
	s := loadState()
	s.Terminal = true
	err := makeDefault(&s)
	return errors.Join(err, saveState(s))
}

// RefreshTerminal rewrites the fragment when this version's profile differs
// from the one on disk (after an update). Only if the terminal part is applied.
func RefreshTerminal() {
	s := loadState()
	if runtime.GOOS != "windows" || !s.Terminal || !ProfileReady() {
		return
	}
	// a new version sets a key the old one did not, or no longer sets one
	// (then makeDefault gives your old value back)
	changed := len(s.OurWT) != len(wtKeys())
	for k := range wtKeys() {
		if _, ok := s.OurWT[k]; !ok {
			changed = true
		}
	}
	if changed && makeDefault(&s) == nil {
		_ = saveState(s)
	}
	_ = RefreshTerminalProfile()
}

// RefreshTerminalProfile applies the palette to the installed profile and window theme.
func RefreshTerminalProfile() error {
	if runtime.GOOS != "windows" || !loadState().Terminal || !ProfileReady() {
		return nil
	}
	f := filepath.Join(FragmentDir(), "jedkx-cli.json")
	data := fragment()
	var profileErr error
	if old, err := os.ReadFile(f); err != nil || !bytes.Equal(old, data) {
		profileErr = config.WriteAtomic(f, data)
	}
	return errors.Join(profileErr, refreshTerminalChrome(config.Load()))
}

func refreshTerminalChrome(cfg config.Config) error {
	var errs []error
	for _, file := range wtSettingsFiles() {
		obj, err := readObject(file)
		if err == nil {
			theme, _ := obj.get("theme")
			var modes map[string]string
			_ = json.Unmarshal(theme, &modes)
			if !sameJSON(theme, json.RawMessage(`"jedkx"`)) && modes["light"] != "jedkx" && modes["dark"] != "jedkx" {
				continue
			}
			var changed bool
			changed, err = upsertTheme(obj, cfg)
			if err == nil && changed {
				err = writeObject(file, obj)
			}
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// fragment is the WT settings fragment: the jedkx scheme and the jedkx-cli profile.
func fragment() []byte {
	cfg := config.Load()
	p := cfg.Palette()
	scheme := map[string]string{
		"name": "jedkx", "background": p.Background, "foreground": p.Text,
		"cursorColor": cfg.AccentColor, "selectionBackground": p.Selection,
	}
	if p.ID == "jedkx" {
		scheme["foreground"] = "#dfe3ea"
	}
	font := "Consolas"
	if p.Classic {
		font = "Cascadia Mono"
	}
	for i, key := range []string{
		"black", "red", "green", "yellow", "blue", "purple", "cyan", "white",
		"brightBlack", "brightRed", "brightGreen", "brightYellow", "brightBlue", "brightPurple", "brightCyan", "brightWhite",
	} {
		scheme[key] = p.ANSI[i]
	}
	frag := map[string]any{
		"schemes": []map[string]string{scheme},
		"profiles": []map[string]any{{
			// a normal shell in the jedkx colours; type jedkx-cli to open the list
			"name":              ProfileName,
			"commandline":       shell(),
			"startingDirectory": "%USERPROFILE%",
			"colorScheme":       "jedkx",
			"font":              map[string]any{"face": font, "size": 11},
			"padding":           "14, 10",
			"cursorShape":       "bar",
			"scrollbarState":    "hidden",
			"closeOnExit":       "always", // panes opened beside the list close with their chat
		}},
	}
	b, _ := json.MarshalIndent(frag, "", "  ")
	return append(b, '\n')
}

// shell is what the jedkx-cli profile runs: PowerShell 7 when installed,
// else Windows PowerShell.
func shell() string {
	if p, err := exec.LookPath("pwsh.exe"); err == nil {
		return quote(p) + " -NoLogo"
	}
	return "powershell.exe -NoLogo"
}

// TerminalApplied reports whether the Windows Terminal part is set up.
func TerminalApplied() bool { return loadState().Terminal }

// TerminalHint is how to make the jedkx-cli profile the one a new Windows
// Terminal opens with; jedkx-cli never changes your default profile.
const TerminalHint = "To open every new terminal in the jedkx look: Windows Terminal › Settings (ctrl+,) › Startup › Default profile → jedkx-cli › Save"

// ProfileReady reports whether new tabs/panes can use the jedkx-cli profile.
func ProfileReady() bool {
	d := FragmentDir()
	if d == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(d, "jedkx-cli.json"))
	return err == nil
}

// ---------------------------------------------------------------- default profile

// fragmentNS is Windows Terminal's namespace for profiles that come from fragments.
var fragmentNS = [16]byte{0xf6, 0x5d, 0xdb, 0x7e, 0x70, 0x6b, 0x44, 0x99, 0x8a, 0x50, 0x40, 0x31, 0x3c, 0xaf, 0x51, 0x0a}

// FragmentProfileGUID is the GUID Windows Terminal gives a fragment profile:
// v5(v5(fragmentNS, app), profile), names hashed as UTF-16LE.
func FragmentProfileGUID(app, profile string) string {
	ns := uuid5(fragmentNS, utf16le(app))
	g := uuid5(ns, utf16le(profile))
	return fmt.Sprintf("{%x-%x-%x-%x-%x}", g[0:4], g[4:6], g[6:8], g[8:10], g[10:16])
}

func utf16le(s string) []byte {
	var b []byte
	for _, r := range utf16.Encode([]rune(s)) {
		b = append(b, byte(r), byte(r>>8))
	}
	return b
}

func uuid5(ns [16]byte, name []byte) [16]byte {
	h := sha1.New()
	h.Write(ns[:])
	h.Write(name)
	var u [16]byte
	copy(u[:], h.Sum(nil))
	u[6] = u[6]&0x0f | 0x50
	u[8] = u[8]&0x3f | 0x80
	return u
}

// wtSettingsFiles are Windows Terminal's settings.json locations (store, preview,
// unpackaged) that exist on this machine.
func wtSettingsFiles() []string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return nil
	}
	candidates := []string{
		filepath.Join(base, "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(base, "Packages", "Microsoft.WindowsTerminalPreview_8wekyb3d8bbwe", "LocalState", "settings.json"),
		filepath.Join(base, "Microsoft", "Windows Terminal", "settings.json"),
	}
	var out []string
	for _, f := range candidates {
		if _, err := os.Stat(f); err == nil {
			out = append(out, f)
		}
	}
	return out
}

func wtTheme(cfg config.Config) map[string]any {
	p := cfg.Palette()
	mode := "dark"
	if p.Light {
		mode = "light"
	}
	window := map[string]any{"applicationTheme": mode, "useMica": false}
	tab := map[string]any{"background": p.Code, "unfocusedBackground": p.Reply, "showCloseButton": "hover"}
	theme := map[string]any{"name": "jedkx", "window": window, "tab": tab}
	accent := cfg.AccentColor
	if !config.ValidColor(accent) {
		accent = p.Accent
	}
	window["frame"], window["unfocusedFrame"] = accent, p.Border
	tabRow := map[string]any{"background": p.Reply, "unfocusedBackground": p.Background}
	if p.ID == "jedkx-classic" {
		// Keep Classic's active tab distinct on the dark red strip.
		if accent == p.Accent {
			window["frame"] = mixAccent(accent, 0, 77)
		}
		tab["background"], tab["unfocusedBackground"] = "#450b0b", "#200707"
		tabRow["background"] = "#160606"
	} else if p.Classic {
		tab["background"], tab["unfocusedBackground"] = mixAccent(accent, 0, 23), mixAccent(accent, 0, 11)
		tabRow["background"] = mixAccent(accent, 0, 7)
	}
	theme["tabRow"] = tabRow
	return theme
}

// wtKeys lists the window-wide setting owned by setup.
func wtKeys() map[string]any {
	// only the window chrome: your profiles and your default profile stay yours
	// (TerminalHint tells you how to make jedkx-cli the default yourself)
	return map[string]any{"theme": "jedkx"}
}

// makeDefault applies wtKeys to each WT settings file, adds the jedkx window
// theme, and records the old values. Files with comments (JSONC) are left alone.
func makeDefault(s *state) error {
	files := wtSettingsFiles()
	if len(files) == 0 {
		return errors.New("Windows Terminal settings not found — open Windows Terminal once, then run jedkx-cli setup again")
	}
	if s.PrevWT == nil {
		s.PrevWT = map[string]map[string]json.RawMessage{}
	}
	oldOurs := s.OurWT
	s.OurWT = map[string]json.RawMessage{}
	var errs []error
	for _, f := range files {
		obj, err := readObject(f)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		prev := s.PrevWT[f]
		if prev == nil {
			prev = map[string]json.RawMessage{}
			s.PrevWT[f] = prev
		}
		// keys an older setup set but this one no longer does (defaultProfile):
		// give them back, unless the user changed them since
		for k, old := range prev {
			if _, still := wtKeys()[k]; still {
				continue
			}
			if cur, ok := obj.getPath(k); ok && sameJSON(cur, oldOurs[k]) {
				if string(old) == "null" {
					obj.delPath(k)
				} else if err := obj.setPath(k, old); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", f, err))
				}
			}
			delete(prev, k)
		}
		for k, v := range wtKeys() {
			old, ok := obj.getPath(k)
			if !ok {
				old = json.RawMessage("null")
			}
			if _, seen := prev[k]; !seen || !sameJSON(old, oldOurs[k]) { // first run, or the user changed it since
				prev[k] = old
			}
			ours, _ := json.Marshal(v)
			if err := obj.setPath(k, ours); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", f, err))
			}
			s.OurWT[k] = ours
		}
		if _, err := upsertTheme(obj, config.Load()); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f, err))
		}
		if err := writeObject(f, obj); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// upsertTheme updates the named entry in place and reports whether it changed.
func upsertTheme(obj *object, cfg config.Config) (bool, error) {
	var list []json.RawMessage
	if cur, ok := obj.get("themes"); ok {
		if err := json.Unmarshal(cur, &list); err != nil {
			return false, errors.New("themes is not a list")
		}
	}
	ours, _ := json.Marshal(wtTheme(cfg))
	for i, entry := range list {
		if !isJedkxTheme(entry) {
			continue
		}
		if sameJSON(entry, ours) {
			return false, nil
		}
		list[i] = ours
		b, _ := json.Marshal(list)
		obj.set("themes", b)
		return true, nil
	}
	b, _ := json.Marshal(append(list, ours))
	obj.set("themes", b)
	return true, nil
}

func isJedkxTheme(entry json.RawMessage) bool {
	var named struct{ Name string }
	return json.Unmarshal(entry, &named) == nil && named.Name == "jedkx"
}

func withoutTheme(list []json.RawMessage) []json.RawMessage {
	out := list[:0:0]
	for _, t := range list {
		if isJedkxTheme(t) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func undoDefault(s state) error {
	var errs []error
	for f, prev := range s.PrevWT {
		if _, err := os.Stat(f); err != nil {
			continue
		}
		obj, err := readObject(f)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for k, old := range prev {
			if cur, ok := obj.getPath(k); ok && !sameJSON(cur, s.OurWT[k]) {
				continue // the user picked something else since
			}
			if string(old) == "null" {
				obj.delPath(k)
			} else if err := obj.setPath(k, old); err != nil {
				errs = append(errs, err)
			}
		}
		if cur, ok := obj.get("themes"); ok {
			var list []json.RawMessage
			if json.Unmarshal(cur, &list) == nil {
				if rest := withoutTheme(list); len(rest) == 0 {
					obj.del("themes")
				} else {
					b, _ := json.Marshal(rest)
					obj.set("themes", b)
				}
			}
		}
		dropFragmentProfile(obj) // WT copies fragment profiles into its list; take ours out
		errs = append(errs, writeObject(f, obj))
	}
	return errors.Join(errs...)
}

// dropFragmentProfile removes the entry Windows Terminal adds to profiles.list
// for our fragment profile ({"source": "jedkx-cli", …}); other entries stay.
func dropFragmentProfile(obj *object) {
	cur, ok := obj.getPath("profiles.list")
	if !ok {
		return
	}
	var list []json.RawMessage
	if json.Unmarshal(cur, &list) != nil {
		return
	}
	keep := list[:0]
	for _, raw := range list {
		var p struct {
			Source string `json:"source"`
		}
		if json.Unmarshal(raw, &p) == nil && p.Source == "jedkx-cli" {
			continue
		}
		keep = append(keep, raw)
	}
	if len(keep) == len(list) {
		return
	}
	b, _ := json.Marshal(keep)
	_ = obj.setPath("profiles.list", b)
}

// RefreshClaude rewrites the jedkx theme file when this version's theme differs
// from the one on disk (after an update). Only if the Claude Code part is applied.
func RefreshClaude() {
	s := loadState()
	if !s.Claude {
		return
	}
	if _, owned := s.OurClaude[progressSetting]; owned {
		exe := paths.InstalledExe()
		if self, err := os.Executable(); err == nil && exe != "" && sameFile(self, exe) {
			if obj, err := readObject(claudeSettings()); err == nil {
				if changed := restoreClaudeProgress(obj, &s); !changed || writeObject(claudeSettings(), obj) == nil {
					_ = saveState(s)
				}
			}
		}
	}
	if !strings.Contains(string(s.OurClaude["hooks"]), "_tabcolor done") && runtime.GOOS == "windows" {
		// set up by a version without (all of) the tab colour hooks: add them once
		// only the installed copy itself: a dev build (go run) or an older copy
		// must not point Claude at a command the installed exe may not know yet
		exe := paths.InstalledExe()
		if self, err := os.Executable(); err == nil && exe != "" && sameFile(self, exe) {
			_ = Claude(exe)
		}
	}
	_ = refreshClaudeTheme()
}

// RefreshClaudeTheme updates the installed jedkx theme after a palette change.
func RefreshClaudeTheme() error {
	if !loadState().Claude {
		return nil
	}
	return refreshClaudeTheme()
}

func refreshClaudeTheme() error {
	cfg := config.Load()
	old, err := os.ReadFile(themeFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	tb := claudeThemeJSON(cfg)
	if bytes.Equal(old, tb) {
		return nil
	}
	return config.WriteAtomic(themeFile(), tb)
}

func sameFile(a, b string) bool {
	x, err1 := os.Stat(a)
	y, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(x, y)
}
