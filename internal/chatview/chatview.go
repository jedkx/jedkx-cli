// Package chatview supplies the optional jedkx-deck mod for interactive Claude Code.
package chatview

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jedkx/jedkx-cli/internal/config"
	"github.com/jedkx/jedkx-cli/internal/paths"
)

//go:embed header/.claude-plugin/plugin.json header/hooks/hooks.json header/hooks/*.tsx header/hooks/deck.ts
var header embed.FS

// sessionData is hooks/session-data.ts: what the deck mod reads at load
// (see header/hooks/session-data.ts for the same shape, used by tsc and tests).
type sessionData struct {
	Motion    bool   `json:"motion"`
	Animation string `json:"animation"`
	NoxColor  string `json:"noxColor"`
	Accent    string `json:"accent"`
	Highlight string `json:"highlight"`
	Success   string `json:"success"`
	Warning   string `json:"warning"`
	Error     string `json:"error"`
	Dim       string `json:"dim"`
	Text      string `json:"text"`
}

// PrepareHeader adds the jedkx-deck mod to this Claude process: "working…"
// above the prompt while a turn runs.
func PrepareHeader(cmd *exec.Cmd, cfg config.Config) error {
	p := cfg.Palette()
	data, err := json.Marshal(sessionData{
		Motion: cfg.Animation, Animation: cfg.WorkingAnimation(), NoxColor: p.NoxColor(),
		Accent: p.Accent, Highlight: p.ChartAccent, Success: p.Success,
		Warning: p.Warning, Error: p.Error, Dim: p.Dim, Text: p.Text,
	})
	if err != nil {
		return err
	}
	module := append([]byte("export default "), data...)
	dir, err := materializePlugin(paths.CacheDir(), header, "header", map[string][]byte{"hooks/session-data.ts": module})
	if err != nil {
		return fmt.Errorf("prepare the jedkx deck: %w", err)
	}
	cmd.Args = append(cmd.Args, "--plugin-dir", dir)
	return nil
}

// A new version gets a new location so existing sessions keep their own mod.
func materializePlugin(cache string, contents embed.FS, root string, generated map[string][]byte) (string, error) {
	files := make(map[string][]byte)
	hash := sha256.New()
	err := fs.WalkDir(contents, root, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := contents.ReadFile(name)
		if err != nil {
			return err
		}
		hash.Write([]byte(name))
		hash.Write([]byte{0})
		hash.Write(data)
		files[name[len(root)+1:]] = data
		return nil
	})
	if err != nil {
		return "", err
	}
	for name, data := range generated {
		hash.Write([]byte(name))
		hash.Write([]byte{0})
		hash.Write(data)
		files[name] = data
	}
	dir := filepath.Join(cache, fmt.Sprintf("claude-chat-%x", hash.Sum(nil)[:12]))
	for name, data := range files {
		if err := writeChanged(filepath.Join(dir, filepath.FromSlash(name)), data); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func writeChanged(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".jedkx-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		// Another launch may have published the same content.
		if old, readErr := os.ReadFile(path); readErr == nil && bytes.Equal(old, data) {
			return nil
		}
		return err
	}
	return nil
}
