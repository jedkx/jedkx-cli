package setup

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jedkx/jedkx-cli/internal/config"
)

func fakeHome(t *testing.T) string {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Setenv("APPDATA", filepath.Join(home, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
	_ = os.MkdirAll(filepath.Join(home, ".claude"), 0o755)
	return home
}

// Apply then Undo must leave settings.json exactly as it was (order, other keys).
func TestClaudeRoundTrip(t *testing.T) {
	home := fakeHome(t)
	orig := "{\n  \"model\": \"opus\",\n  \"statusLine\": {\n    \"type\": \"command\",\n    \"command\": \"node old.js\"\n  },\n  \"permissions\": {\n    \"allow\": [\n      \"Bash(git status)\"\n    ]\n  }\n}\n"
	sp := filepath.Join(home, ".claude", "settings.json")
	_ = os.WriteFile(sp, []byte(orig), 0o600)

	exe := filepath.Join(home, "x y", "jedkx-cli.exe") // a space: the command must be quoted
	if err := Claude(exe); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(sp)
	var m map[string]any
	if err := json.Unmarshal(got, &m); err != nil {
		t.Fatal(err)
	}
	if m["theme"] != "custom:jedkx" || !strings.Contains(m["statusLine"].(map[string]any)["command"].(string), `"`+filepath.ToSlash(exe)+`" statusline`) {
		t.Fatalf("not applied: %s", got)
	}
	if strings.Index(string(got), `"model"`) > strings.Index(string(got), `"permissions"`) {
		t.Fatal("key order changed")
	}
	if _, err := os.Stat(themeFile()); err != nil {
		t.Fatal("theme file missing")
	}
	if err := Claude("again.exe"); err != nil { // re-apply must not forget the original
		t.Fatal(err)
	}
	if err := Undo(io.Discard); err != nil {
		t.Fatal(err)
	}
	back, _ := os.ReadFile(sp)
	if string(back) != orig {
		t.Fatalf("undo did not restore:\n%s\nwant:\n%s", back, orig)
	}
	if _, err := os.Stat(themeFile()); !os.IsNotExist(err) {
		t.Fatal("theme file left behind")
	}
}

// The tab hook replaces another tab colourer, keeps the user's other hooks, and undo gives the old hooks back.
func TestTabHook(t *testing.T) {
	home := fakeHome(t)
	sp := filepath.Join(home, ".claude", "settings.json")
	orig := `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"C:/x/tabstate.exe color"}]}],"Stop":[{"hooks":[{"type":"command","command":"say done"}]}]}}`
	_ = os.WriteFile(sp, []byte(orig), 0o600)
	if err := Claude("j.exe"); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		t.Skip("tab colours are Windows only")
	}
	got, _ := os.ReadFile(sp)
	if strings.Contains(string(got), "tabstate") || !strings.Contains(string(got), "_tabcolor") || !strings.Contains(string(got), "say done") {
		t.Fatalf("hooks wrong: %s", got)
	}
	if err := Claude("j.exe"); err != nil { // again: still one hook
		t.Fatal(err)
	}
	got, _ = os.ReadFile(sp)
	if strings.Count(string(got), "_tabcolor") != 3 || !strings.Contains(string(got), "_tabcolor done") {
		t.Fatalf("hook doubled: %s", got)
	}
	_ = Undo(io.Discard)
	back, _ := os.ReadFile(sp)
	if !strings.Contains(string(back), "tabstate") || strings.Contains(string(back), "_tabcolor") {
		t.Fatalf("undo did not give the old hooks back: %s", back)
	}
}

// A value the user changed after setup is theirs: undo keeps it.
func TestUndoKeepsUserChange(t *testing.T) {
	home := fakeHome(t)
	sp := filepath.Join(home, ".claude", "settings.json")
	if err := Claude("j.exe"); err != nil {
		t.Fatal(err)
	}
	o, _ := readObject(sp)
	o.set("theme", json.RawMessage(`"light"`))
	_ = writeObject(sp, o)
	_ = Undo(io.Discard)
	o, _ = readObject(sp)
	if v, _ := o.get("theme"); string(v) != `"light"` {
		t.Fatalf("user theme lost: %s", v)
	}
	if _, ok := o.get("statusLine"); ok {
		t.Fatal("statusLine did not exist before, must be removed")
	}
}

func TestThemePaletteAppliesToClaudeAndTerminal(t *testing.T) {
	fakeHome(t)
	cfg := config.Default()
	cfg.Theme = "rose-pine-dawn"
	cfg.AccentColor = ""
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	var claude struct {
		Base      string
		Overrides map[string]string
	}
	if err := json.Unmarshal(claudeThemeJSON(config.Load()), &claude); err != nil {
		t.Fatal(err)
	}
	var terminal struct{ Schemes []map[string]string }
	if err := json.Unmarshal(fragment(), &terminal); err != nil {
		t.Fatal(err)
	}
	scheme := terminal.Schemes[0]
	if claude.Base != "light" || claude.Overrides["claude"] != "#61508c" ||
		scheme["cursorColor"] != claude.Overrides["claude"] ||
		scheme["background"] != "#f1e8df" || scheme["foreground"] != claude.Overrides["text"] {
		t.Fatalf("Claude and Terminal are out of sync: %+v, %+v", claude, scheme)
	}
}

func TestClaudeProgressMigration(t *testing.T) {
	for _, tt := range []struct {
		name, current, previous, want string
	}{
		{"previously unset", "false", "null", ""},
		{"previously enabled", "false", "true", "true"},
		{"previously disabled", "false", "false", "false"},
		{"enabled by user after setup", "true", "null", "true"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := fakeHome(t)
			sp := filepath.Join(dir, ".claude", "settings.json")
			if err := os.WriteFile(sp, []byte(`{"`+progressSetting+`":`+tt.current+`}`), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := saveState(state{
				Claude:     true,
				PrevClaude: map[string]json.RawMessage{progressSetting: json.RawMessage(tt.previous)},
				OurClaude:  map[string]json.RawMessage{progressSetting: json.RawMessage("false")},
			}); err != nil {
				t.Fatal(err)
			}
			cfg := config.Default()
			cfg.AccentColor = "#5599cc"
			cfg.ClaudeColors = map[string]string{"userMessageBackground": "#112233"}
			if err := config.Save(cfg); err != nil {
				t.Fatal(err)
			}
			if err := Claude("j.exe"); err != nil {
				t.Fatal(err)
			}
			theme, err := os.ReadFile(themeFile())
			if err != nil || !strings.Contains(string(theme), `"claude": "#5599cc"`) ||
				!strings.Contains(string(theme), `"userMessageBackground": "#112233"`) {
				t.Fatalf("Claude accent: %s, %v", theme, err)
			}
			for _, undo := range []bool{false, true} {
				if undo {
					if err := Undo(io.Discard); err != nil {
						t.Fatal(err)
					}
				}
				obj, err := readObject(sp)
				if err != nil {
					t.Fatal(err)
				}
				v, _ := obj.get(progressSetting)
				if string(v) != tt.want {
					t.Fatalf("undo=%v: progress setting = %q, want %q", undo, v, tt.want)
				}
			}
		})
	}
}

func TestTerminalFragment(t *testing.T) {
	fakeHome(t)
	if err := Terminal(`C:\x\jedkx-cli.exe`); err != nil {
		t.Skip(err) // non-Windows
	}
	if !ProfileReady() {
		t.Fatal("fragment not written")
	}
	_ = Undo(io.Discard)
	if ProfileReady() {
		t.Fatal("fragment not removed")
	}
}

// Sanity value from Microsoft's fragment docs: app "Git", profile "Git Bash".
func TestFragmentProfileGUID(t *testing.T) {
	if got := FragmentProfileGUID("Git", "Git Bash"); got != "{2ece5bfe-50ed-5f3a-ab87-5cd4baafed2b}" {
		t.Fatalf("got %s", got)
	}
}

func TestDefaultProfileRoundTrip(t *testing.T) {
	home := fakeHome(t)
	wt := filepath.Join(home, "local", "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json")
	_ = os.MkdirAll(filepath.Dir(wt), 0o755)
	orig := "{\n  \"$schema\": \"https://aka.ms/terminal-profiles-schema\",\n  \"defaultProfile\": \"{61c54bbd-c2c6-5271-96e7-009a87ff44bf}\",\n  \"profiles\": {\n    \"list\": []\n  }\n}\n"
	_ = os.WriteFile(wt, []byte(orig), 0o600)
	if err := Terminal(`C:\x\jedkx-cli.exe`); err != nil {
		t.Skip(err)
	}
	o, _ := readObject(wt)
	if v, _ := o.get("defaultProfile"); strings.Contains(string(v), FragmentProfileGUID("jedkx-cli", ProfileName)) {
		t.Fatalf("the default profile must stay the user's: %s", v)
	}
	if _, ok := o.getPath("profiles.defaults.colorScheme"); ok {
		t.Fatal("other profiles must keep their own colours")
	}
	if v, _ := o.get("theme"); string(v) != `"jedkx"` {
		t.Fatalf("window theme not set: %s", v)
	}
	_ = Undo(io.Discard)
	if back, _ := os.ReadFile(wt); string(back) != orig {
		t.Fatalf("not restored:\n%s", back)
	}
}

// A real-looking WT file (4-space indent, own scheme and theme) round-trips byte for byte.
func TestWindowsTerminalRoundTrip(t *testing.T) {
	home := fakeHome(t)
	wt := filepath.Join(home, "local", "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json")
	_ = os.MkdirAll(filepath.Dir(wt), 0o755)
	orig := `{
    "$schema": "https://aka.ms/terminal-profiles-schema",
    "defaultProfile": "{61c54bbd-c2c6-5271-96e7-009a87ff44bf}",
    "profiles": {
        "defaults": {
            "colorScheme": "Minimal Dark",
            "cursorShape": "bar"
        },
        "list": []
    },
    "themes": [
        {
            "name": "Minimal Dark"
        }
    ],
    "theme": "Minimal Dark"
}
`
	_ = os.WriteFile(wt, []byte(orig), 0o600)
	if err := Terminal(`C:\x\jedkx-cli.exe`); err != nil {
		t.Skip(err)
	}
	o, _ := readObject(wt)
	for path, want := range map[string]string{"theme": `"jedkx"`, "profiles.defaults.colorScheme": `"Minimal Dark"`} {
		if v, _ := o.getPath(path); string(v) != want {
			t.Fatalf("%s = %s, want %s", path, v, want)
		}
	}
	if v, _ := o.getPath("profiles.defaults.cursorShape"); string(v) != `"bar"` {
		t.Fatal("other profile defaults must stay")
	}
	_ = Undo(io.Discard)
	if back, _ := os.ReadFile(wt); string(back) != orig {
		t.Fatalf("not restored:\n%s", back)
	}
}

func TestTerminalChromeFollowsPaletteOnlyWhenSelected(t *testing.T) {
	home := fakeHome(t)
	wt := filepath.Join(home, "local", "Microsoft", "Windows Terminal", "settings.json")
	if err := os.MkdirAll(filepath.Dir(wt), 0o755); err != nil {
		t.Fatal(err)
	}
	original := `{"theme":"jedkx","defaultProfile":"mine","themes":[{"name":"mine"},{"name":"jedkx"},{"name":"last"}]}`
	if err := os.WriteFile(wt, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Theme, cfg.AccentColor = "rose-pine-dawn", "#61508c"
	if err := refreshTerminalChrome(cfg); err != nil {
		t.Fatal(err)
	}
	obj, err := readObject(wt)
	if err != nil {
		t.Fatal(err)
	}
	themes, _ := obj.get("themes")
	var list []json.RawMessage
	if err := json.Unmarshal(themes, &list); err != nil || len(list) != 3 {
		t.Fatalf("invalid themes: %s, %v", themes, err)
	}
	if !sameJSON(list[0], json.RawMessage(`{"name":"mine"}`)) ||
		!sameJSON(list[2], json.RawMessage(`{"name":"last"}`)) {
		t.Fatalf("other themes changed: %s", themes)
	}
	var chrome struct {
		TabRow map[string]string
		Window map[string]any
	}
	if err := json.Unmarshal(list[1], &chrome); err != nil ||
		chrome.Window["frame"] != "#61508c" || chrome.Window["applicationTheme"] != "light" ||
		chrome.TabRow["background"] != "#fffbf5" {
		t.Fatalf("wrong window palette: %s, %v", list[1], err)
	}
	if value, _ := obj.get("defaultProfile"); string(value) != `"mine"` {
		t.Fatalf("default profile changed: %s", value)
	}
	obj.set("theme", json.RawMessage(`"mine"`))
	if err := writeObject(wt, obj); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(wt)
	if err := refreshTerminalChrome(config.Default()); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(wt); string(after) != string(before) {
		t.Fatal("the user's active window theme was overwritten")
	}
}

// Backup keeps the tree below home: <backup>/.claude/settings.json.
func TestBackupKeepsTree(t *testing.T) {
	home := fakeHome(t)
	_ = os.WriteFile(filepath.Join(home, ".claude", "settings.json"), []byte(`{"a":1}`), 0o600)
	_ = os.MkdirAll(filepath.Join(home, ".claude", "themes"), 0o755)
	_ = os.WriteFile(filepath.Join(home, ".claude", "themes", "mine.json"), []byte(`{}`), 0o600)
	root, err := Backup(t.TempDir(), All)
	if err != nil || root == "" {
		t.Fatal(root, err)
	}
	for _, f := range []string{filepath.Join(".claude", "settings.json"), filepath.Join(".claude", "themes", "mine.json")} {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			t.Fatalf("%s not backed up", f)
		}
	}
}

// v0.1.2 set the default profile and every profile's colours; the next start
// of a newer version gives both back.
func TestRefreshGivesBackDroppedKeys(t *testing.T) {
	home := fakeHome(t)
	wt := filepath.Join(home, "local", "Packages", "Microsoft.WindowsTerminal_8wekyb3d8bbwe", "LocalState", "settings.json")
	_ = os.MkdirAll(filepath.Dir(wt), 0o755)
	_ = os.WriteFile(wt, []byte("{\n  \"defaultProfile\": \"{ours}\",\n  \"profiles\": {\n    \"defaults\": {\n      \"colorScheme\": \"jedkx\"\n    }\n  }\n}\n"), 0o600)
	if err := Terminal("x"); err != nil {
		t.Skip(err)
	}
	s := loadState()
	s.PrevWT[wt]["defaultProfile"] = json.RawMessage(`"{61c54bbd-c2c6-5271-96e7-009a87ff44bf}"`)
	s.PrevWT[wt]["profiles.defaults.colorScheme"] = json.RawMessage(`"Minimal Dark"`)
	s.OurWT["defaultProfile"] = json.RawMessage(`"{ours}"`)
	s.OurWT["profiles.defaults.colorScheme"] = json.RawMessage(`"jedkx"`)
	_ = saveState(s)

	RefreshTerminal()
	o, _ := readObject(wt)
	if v, _ := o.get("defaultProfile"); string(v) != `"{61c54bbd-c2c6-5271-96e7-009a87ff44bf}"` {
		t.Fatalf("default profile not given back: %s", v)
	}
	if v, _ := o.getPath("profiles.defaults.colorScheme"); string(v) != `"Minimal Dark"` {
		t.Fatalf("profile colours not given back: %s", v)
	}
}
