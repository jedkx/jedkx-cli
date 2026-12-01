package launch

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jedkx/jedkx-cli/internal/config"
	"github.com/jedkx/jedkx-cli/internal/meta"
	"github.com/jedkx/jedkx-cli/internal/source/claude"
)

// Tab colour per project: Claude Code runs `jedkx-cli _tabcolor` when a chat
// starts (a SessionStart hook that setup adds). It picks a shade of the active
// palette from the project's name and paints the Windows Terminal tab with it.

// TabColorCommand is the hidden subcommand the hook runs.
const TabColorCommand = "_tabcolor"

// OSC 4 writes into palette slots 200+ and DECAC gives the tab its slot.
const tabSlot = 200

// doneColour marks a tab whose chat has finished and waits for you (the Stop
// hook); your next message (UserPromptSubmit) gives the project shade back.
const doneSlot = 206

func doneSequence(color string) string {
	if !config.ValidColor(color) {
		color = config.DefaultDoneColor
	}
	return tabColorSequence(doneSlot, color)
}

// tabSequence is what goes to the terminal for this project folder.
func tabSequence(dir string, cfg config.Config) string {
	root := dir
	for d := dir; d != "" && d != filepath.Dir(d); d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			root = d
			break
		}
	}
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(filepath.Base(root))))
	weights := [...]int{8, 14, 20, 26, 32}
	i := int(h.Sum32() % uint32(len(weights)))
	palette := cfg.Palette()
	accent := cfg.AccentColor
	if !config.ValidColor(accent) {
		accent = palette.Accent
	}
	blend := func(offset int) int {
		base, _ := strconv.ParseUint(palette.Code[offset:offset+2], 16, 8)
		tint, _ := strconv.ParseUint(accent[offset:offset+2], 16, 8)
		weight := weights[i]
		return (int(base)*(100-weight) + int(tint)*weight) / 100
	}
	color := fmt.Sprintf("#%02x%02x%02x", blend(1), blend(3), blend(5))
	return tabColorSequence(tabSlot+i, color)
}

func tabColorSequence(slot int, color string) string {
	return fmt.Sprintf("\x1b]4;%d;rgb:%s/%s/%s\x1b\\\x1b[2;15;%d,|", slot, color[1:3], color[3:5], color[5:7], slot)
}

// RunTabColor is the hook's body; it never fails (a hook must not break a chat).
// "done" (the Stop hook) marks the tab as finished.
func RunTabColor(args []string) int {
	title := tabTitle()
	if len(args) > 0 && args[0] == "done" {
		writeToClaudeConsole(title + doneSequence(config.Load().DoneColor))
		return 0
	}
	dir, err := os.Getwd()
	if err != nil {
		return 0
	}
	writeToClaudeConsole(title + tabSequence(dir, config.Load()))
	return 0
}

// tabTitle updates the marker for the chat in this pane or tab. In fixed-title
// mode it also sets the title to the name used by the list.
func tabTitle() string {
	if os.Getenv(TabKeyEnv) == "" {
		return ""
	}
	var in struct {
		SessionID      string `json:"session_id"`
		TranscriptPath string `json:"transcript_path"`
	}
	done := make(chan struct{})
	go func() { // Claude sends the hook's input and closes stdin; never wait long
		_ = json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&in)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		return ""
	}
	name := ""
	fixed := os.Getenv(fixedTabTitleEnv) == "1"
	if fixed && in.SessionID != "" {
		name = meta.Load(meta.File()).Get("claude:" + in.SessionID).Name
	}
	if name == "" && in.TranscriptPath != "" {
		if s, ok := claude.ParseFile(in.TranscriptPath); ok {
			name = s.Label()
		}
	}
	name = strings.Map(func(r rune) rune { // no control characters in a title
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	if r := []rune(name); len(r) > 40 {
		name = string(r[:39]) + "…"
	}
	shown := name
	if shown == "" {
		shown = os.Getenv(tabTitleEnv) // not named yet: the tab keeps its first title
	}
	if in.SessionID != "" {
		pid, _ := strconv.Atoi(os.Getenv(tabPIDEnv))
		claim("claude:"+in.SessionID, pid, shown, os.Getenv(tabWhereEnv))
	}
	if name == "" || !fixed {
		return ""
	}
	return "\x1b]0;" + name + "\x07"
}
