package chatview

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestPrepareKeepsResumeAndUsesLocalPlugin(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("LOCALAPPDATA", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	cmd := exec.Command("claude", "--resume", "session-id")
	if err := Prepare(cmd, Options{Mod: true}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cmd.Args[:4], []string{"claude", "--resume", "session-id", "--plugin-dir"}) ||
		cmd.Args[5] != "--settings" || filepath.Dir(cmd.Args[6]) != cmd.Args[4] {
		t.Fatalf("bad command: %q", cmd.Args)
	}
	for _, name := range []string{".claude-plugin/plugin.json", "hooks/hooks.json", "hooks/code.tsx", "hooks/register.tsx", "hooks/rail.tsx", "hooks/rich.tsx", "renderer.json"} {
		got, err := os.ReadFile(filepath.Join(cmd.Args[4], filepath.FromSlash(name)))
		want, _ := plugin.ReadFile("plugin/" + name)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("embedded file %s: %v", name, err)
		}
	}
}

func TestPrepareDisplayOptionsOnlyWithMod(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("LOCALAPPDATA", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	for _, mod := range []bool{false, true} {
		cmd := exec.Command("claude", "--resume", "session-id")
		if err := Prepare(cmd, Options{
			Mod: mod, ReplyFrame: true,
			ChartAccent: "#72dfc9", FlowchartAccent: "#f0bb76",
		}); err != nil {
			t.Fatal(err)
		}
		if !mod {
			if !slices.Equal(cmd.Args, []string{"claude", "--resume", "session-id"}) {
				t.Fatalf("disabled mod changed the command: %q", cmd.Args)
			}
			continue
		}
		if !slices.Contains(cmd.Args, "--plugin-dir") || cmd.Args[len(cmd.Args)-2] != "--settings" {
			t.Fatalf("missing display settings: %q", cmd.Args)
		}
		data, err := os.ReadFile(cmd.Args[len(cmd.Args)-1])
		if err != nil {
			t.Fatal(err)
		}
		var opts struct {
			TUI string
			Env map[string]string
		}
		if err := json.Unmarshal(data, &opts); err != nil {
			t.Fatal(err)
		}
		if opts.TUI != "fullscreen" || opts.Env["JEDKX_CLAUDE_REPLY_FRAME"] != "1" ||
			opts.Env["JEDKX_CLAUDE_CHART_ACCENT"] != "#72dfc9" ||
			opts.Env["JEDKX_CLAUDE_FLOWCHART_ACCENT"] != "#f0bb76" {
			t.Fatalf("unexpected launch settings: %v", opts)
		}
	}
}
