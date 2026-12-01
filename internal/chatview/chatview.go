// Package chatview supplies the optional jedkx mod for interactive Claude Code.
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

	"github.com/jedkx/jedkx-cli/internal/paths"
)

//go:embed plugin/.claude-plugin/plugin.json plugin/hooks/hooks.json plugin/hooks/register.tsx plugin/hooks/rail.tsx plugin/hooks/rich.tsx plugin/renderer.json
var plugin embed.FS

type Options struct {
	Mod, ReplyFrame              bool
	ChartAccent, FlowchartAccent string
}

// Prepare adds the selected mod and its display settings to this Claude process.
func Prepare(cmd *exec.Cmd, options Options) error {
	if !options.Mod {
		return nil
	}
	dir, err := materialize(paths.CacheDir())
	if err != nil {
		return fmt.Errorf("prepare Claude chat view: %w", err)
	}
	settings := filepath.Join(dir, "renderer.json")
	env := make(map[string]string)
	if options.ReplyFrame {
		env["JEDKX_CLAUDE_REPLY_FRAME"] = "1"
	}
	if options.ChartAccent != "" {
		env["JEDKX_CLAUDE_CHART_ACCENT"] = options.ChartAccent
	}
	if options.FlowchartAccent != "" {
		env["JEDKX_CLAUDE_FLOWCHART_ACCENT"] = options.FlowchartAccent
	}
	if len(env) > 0 {
		opts := map[string]any{"tui": "fullscreen", "env": env}
		data, err := json.Marshal(opts)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		settings = filepath.Join(paths.CacheDir(), "claude-settings", fmt.Sprintf("%x.json", sum[:12]))
		if err := writeChanged(settings, data); err != nil {
			return fmt.Errorf("prepare Claude chat settings: %w", err)
		}
	}
	cmd.Args = append(cmd.Args, "--plugin-dir", dir, "--settings", settings)
	return nil
}

// A new version gets a new location so existing sessions keep their own mod.
func materialize(cache string) (string, error) {
	files := make(map[string][]byte)
	hash := sha256.New()
	err := fs.WalkDir(plugin, "plugin", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := plugin.ReadFile(name)
		if err != nil {
			return err
		}
		hash.Write([]byte(name))
		hash.Write([]byte{0})
		hash.Write(data)
		files[name[len("plugin/"):]] = data
		return nil
	})
	if err != nil {
		return "", err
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
