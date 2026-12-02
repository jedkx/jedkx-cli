package config

import "testing"

func TestRemovedClaudePaletteFallsBackToClassic(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	for _, tt := range []struct {
		theme, accent, want string
	}{
		{"claude-light-ansi", "#9e4c34", DefaultAccentColor},
		{"claude-dark", "#d97757", DefaultAccentColor},
		{"claude-auto", "#21446b", "#21446b"},
	} {
		cfg := Default()
		cfg.Theme, cfg.AccentColor = tt.theme, tt.accent
		if err := Save(cfg); err != nil {
			t.Fatal(err)
		}
		if got := Load(); got.Theme != "jedkx-classic" || got.AccentColor != tt.want {
			t.Fatalf("%s: got theme %q and accent %q", tt.theme, got.Theme, got.AccentColor)
		}
	}
}
