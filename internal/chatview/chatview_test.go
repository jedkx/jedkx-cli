package chatview

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jedkx/jedkx-cli/internal/config"
)

func TestPrepareHeaderKeepsResumeAndWritesThePlugin(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("LOCALAPPDATA", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	cmd := exec.Command("claude", "--resume", "session-id")
	if err := PrepareHeader(cmd, config.Default()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cmd.Args[:4], []string{"claude", "--resume", "session-id", "--plugin-dir"}) || len(cmd.Args) != 5 {
		t.Fatalf("bad command: %q", cmd.Args)
	}
	for _, name := range []string{".claude-plugin/plugin.json", "hooks/hooks.json", "hooks/band.tsx", "hooks/deck.ts", "hooks/register.tsx"} {
		got, err := os.ReadFile(filepath.Join(cmd.Args[4], filepath.FromSlash(name)))
		want, _ := header.ReadFile("header/" + name)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("embedded file %s: %v", name, err)
		}
	}
	module, err := os.ReadFile(filepath.Join(cmd.Args[4], "hooks", "session-data.ts"))
	if err != nil {
		t.Fatal(err)
	}
	var data sessionData
	if err := json.Unmarshal(bytes.TrimPrefix(module, []byte("export default ")), &data); err != nil {
		t.Fatal(err)
	}
	for name, color := range map[string]string{
		"nox": data.NoxColor, "accent": data.Accent, "highlight": data.Highlight, "success": data.Success,
		"warning": data.Warning, "error": data.Error, "dim": data.Dim, "text": data.Text,
	} {
		if len(color) != 7 || color[0] != '#' {
			t.Fatalf("session data color %s is %q", name, color)
		}
	}
}
