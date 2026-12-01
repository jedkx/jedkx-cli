package launch

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/jedkx/jedkx-cli/internal/config"
)

func TestWindowsTerminalTitleArgs(t *testing.T) {
	for _, tt := range []struct {
		name   string
		claude bool
		fixed  bool
		want   []string
	}{
		{"Claude chooses its title", true, false, []string{"--useApplicationTitle"}},
		{"fixed Claude title", true, true, []string{"--title", `a\;b`, "--useApplicationTitle"}},
		{"Codex title", false, false, []string{"--title", `a\;b`, "--suppressApplicationTitle"}},
	} {
		if got := wtTitleArgs("a;b", tt.claude, tt.fixed); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestClaudeInside(t *testing.T) {
	cases := map[bool]*exec.Cmd{
		true:  exec.Command("jedkx-cli", "_pane", "0", "-", "tab", "x", "--", `C:\bin\claude.exe`, "--resume", "1"),
		false: exec.Command("jedkx-cli", "_pane", "0", "-", "tab", "x", "--", "codex", "resume", "1"),
	}
	for want, c := range cases {
		if got := claudeInside(c); got != want {
			t.Errorf("%v: got %v", c.Args, got)
		}
	}
	if !claudeInside(exec.Command("claude")) {
		t.Error("plain claude")
	}
}

func TestTabTitleOnlyInOurTabs(t *testing.T) {
	t.Setenv(TabKeyEnv, "")
	if tabTitle() != "" {
		t.Fatal("outside a jedkx-cli tab the title is Claude's")
	}
}

func TestDoneSequenceUsesConfiguredColor(t *testing.T) {
	if got := doneSequence("#4082ff"); !strings.Contains(got, "rgb:40/82/ff") {
		t.Fatalf("configured color missing: %q", got)
	}
	if got := doneSequence("invalid"); !strings.Contains(got, "rgb:24/47/41") {
		t.Fatalf("default color missing: %q", got)
	}
}

func TestProjectTabUsesSelectedPalette(t *testing.T) {
	dir := t.TempDir()
	base := config.Default()
	dawn := base
	dawn.Theme, dawn.AccentColor = "rose-pine-dawn", "#61508c"
	first, second := tabSequence(dir, base), tabSequence(dir, dawn)
	if first == second || first[:8] != second[:8] {
		t.Fatalf("expected a new shade in the same project slot: %q, %q", first, second)
	}
}

func TestClaimMovesTheMarker(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	claim("claude:old", os.Getpid(), "old chat", "tab")
	claim("claude:new", os.Getpid(), "new chat", "tab") // /clear in the same tab
	if _, err := os.Stat(markerFile("claude:old")); err == nil {
		t.Fatal("the chat that left the tab keeps a marker")
	}
	b, err := os.ReadFile(markerFile("claude:new"))
	if err != nil || !strings.Contains(string(b), "new chat") {
		t.Fatalf("new marker: %s %v", b, err)
	}
}
