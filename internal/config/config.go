// Package config stores user settings in ConfigDir/config.json.
package config

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jedkx/jedkx-cli/internal/paths"
)

const (
	DefaultAccentColor = "#e64336"
	DefaultDoneColor   = "#244741"
)

// Config is the full settings file. Zero value is never used directly: Load applies defaults.
type Config struct {
	UpdateCheck      bool              `json:"update_check"` // on every start, in the background, GitHub Releases only
	AutoUpdate       bool              `json:"auto_update"`  // apply updates without asking
	Animation        bool              `json:"animation"`    // motion in the launcher
	ShowClaude       bool              `json:"show_claude"`  // list Claude Code chats
	ShowCodex        bool              `json:"show_codex"`   // list Codex chats
	AccentColor      string            `json:"accent_color"`
	Theme            string            `json:"theme,omitempty"`
	DoneColor        string            `json:"done_color"`
	FixedClaudeTitle bool              `json:"fixed_claude_title"`
	ClaudeColors     map[string]string `json:"claude_colors,omitempty"`
	ClaudeAnimation  string            `json:"claude_animation,omitempty"` // the "working" animation inside Claude and the launcher (Animations); off = none
	Mouse            bool              `json:"mouse"`                      // clicks in the list; off gives the terminal its own text selection back
}

// Hidden returns the tools the user chose not to list.
func Hidden(c Config) []string {
	var out []string
	if !c.ShowClaude {
		out = append(out, "claude")
	}
	if !c.ShowCodex {
		out = append(out, "codex")
	}
	return out
}

// Default is what a fresh install uses.
func Default() Config {
	return Config{
		UpdateCheck: true, AutoUpdate: true, Animation: true, ShowClaude: true, ShowCodex: true, Mouse: true,
		AccentColor: DefaultAccentColor, DoneColor: DefaultDoneColor,
	}
}

// File is the settings path.
func File() string { return filepath.Join(paths.ConfigDir(), "config.json") }

// Load reads settings; missing file or keys fall back to defaults.
func Load() Config {
	c := Default()
	b, err := os.ReadFile(File())
	if err == nil {
		c.AccentColor = ""
		_ = json.Unmarshal(b, &c)
	}
	var previousDefault string
	switch c.Theme {
	case "claude-auto", "claude-dark", "claude-dark-ansi", "claude-dark-daltonized":
		previousDefault = "#d97757"
	case "claude-light", "claude-light-ansi", "claude-light-daltonized":
		previousDefault = "#9e4c34"
	case "catppuccin-mocha": // only jedkx palettes are offered now
		previousDefault = "#cba6f7"
	case "nord":
		previousDefault = "#88c0d0"
	case "rose-pine-dawn":
		previousDefault = "#61508c"
	}
	if previousDefault != "" {
		c.Theme = classic.ID
		if strings.EqualFold(c.AccentColor, previousDefault) {
			c.AccentColor = ""
		}
	}
	if !ValidColor(c.AccentColor) {
		c.AccentColor = c.Palette().Accent
	}
	if !ValidColor(c.DoneColor) {
		c.DoneColor = DefaultDoneColor
	}
	return c
}

// ValidColor accepts the six-digit RGB format used by the settings screen.
func ValidColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := hex.DecodeString(s[1:])
	return err == nil
}

// Save writes settings atomically.
func Save(c Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return WriteAtomic(File(), b)
}

// keys maps "update.check" style names to fields.
var keys = map[string]func(*Config) *bool{
	"update.check": func(c *Config) *bool { return &c.UpdateCheck },
	"update.auto":  func(c *Config) *bool { return &c.AutoUpdate },
	"animation":    func(c *Config) *bool { return &c.Animation },
	"claude":       func(c *Config) *bool { return &c.ShowClaude },
	"codex":        func(c *Config) *bool { return &c.ShowCodex },
	"mouse":        func(c *Config) *bool { return &c.Mouse },
}

// removed keys are still accepted (and do nothing) so old scripts keep working.
var removed = map[string]string{
	"claude.chat-view":   "claude.chat-view was removed: Claude opens in its own interface",
	"claude.reply-frame": "claude.reply-frame was removed with the live chat view",
}

// Removed returns a note when key is one that no longer does anything.
func Removed(key string) (string, bool) {
	note, ok := removed[key]
	return note, ok
}

// Animations are the "Claude working" animations, the first the default:
// a light sweeping across "working…", Codex's nine rolling bars, a thin
// braille wave, an equalizer, or none.
var Animations = []string{"shimmer", "pulse", "wave", "equalizer", "off"}

// WorkingAnimation is the chosen animation, the default where none or an
// unknown one is set.
func (c Config) WorkingAnimation() string {
	for _, a := range Animations {
		if c.ClaudeAnimation == a {
			return a
		}
	}
	return Animations[0]
}

const animationKey = "claude.animation"

// Keys lists settable keys.
func Keys() []string {
	out := make([]string, 0, len(keys)+2)
	for k := range keys {
		out = append(out, k)
	}
	out = append(out, animationKey, "claude.deck")
	sort.Strings(out)
	return out
}

// Value is a key's value as the config command prints it: on / off, or the
// animation's name.
func Value(c Config, key string) (string, error) {
	if key == animationKey {
		return c.WorkingAnimation(), nil
	}
	v, err := Get(c, key)
	if v {
		return "on", err
	}
	return "off", err
}

// Get returns a key's value.
func Get(c Config, key string) (bool, error) {
	if _, gone := removed[key]; gone {
		return false, nil
	}
	switch key {
	case "claude.deck": // the older switch: on while any animation is
		return c.WorkingAnimation() != "off", nil
	case animationKey:
		return c.WorkingAnimation() != "off", nil
	}
	f, ok := keys[key]
	if !ok {
		return false, fmt.Errorf("unknown key %q (keys: %s)", key, strings.Join(Keys(), ", "))
	}
	return *f(&c), nil
}

// Set parses on/off/true/false and stores it.
func Set(c *Config, key, value string) error {
	if _, gone := removed[key]; gone {
		return nil
	}
	switch key {
	case animationKey:
		for _, a := range Animations {
			if strings.EqualFold(value, a) {
				c.ClaudeAnimation = a
				return nil
			}
		}
		return fmt.Errorf("value must be one of %s, got %q", strings.Join(Animations, ", "), value)
	case "claude.deck":
		switch strings.ToLower(value) {
		case "on", "true", "1", "yes":
			if c.WorkingAnimation() == "off" {
				c.ClaudeAnimation = ""
			}
		case "off", "false", "0", "no":
			c.ClaudeAnimation = "off"
		default:
			return fmt.Errorf("value must be on or off, got %q", value)
		}
		return nil
	}
	f, ok := keys[key]
	if !ok {
		return fmt.Errorf("unknown key %q (keys: %s)", key, strings.Join(Keys(), ", "))
	}
	switch strings.ToLower(value) {
	case "on", "true", "1", "yes":
		*f(c) = true
	case "off", "false", "0", "no":
		*f(c) = false
	default:
		return fmt.Errorf("value must be on or off, got %q", value)
	}
	return nil
}

// WriteAtomic writes via a temp file + rename so a crash never leaves a half file.
func WriteAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
