package launch

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/jedkx/jedkx-cli/internal/paths"
)

// Chats opened from the list (beside it or in a tab) leave a small marker while
// they run: <cache>/open/<key>.json with the wrapper's pid, the tab title and
// where it is. Enter on a chat that already runs focuses it instead of starting
// a second copy. An obsolete marker is dropped when checking for a duplicate.
// Chats started outside jedkx-cli leave no marker.

// Opened is a running chat that jedkx-cli started.
type Opened struct {
	Key   string `json:"key,omitempty"`
	PID   int    `json:"pid"`
	Start int64  `json:"start"` // the process's start time: a reused pid is not this process
	Title string `json:"title"`
	Where string `json:"where"` // "pane" or "tab"
}

func openDir() string { return filepath.Join(paths.CacheDir(), "open") }

// markerFile maps a session key ("claude:abc") to its marker file.
func markerFile(key string) string {
	safe := strings.Map(func(r rune) rune {
		if r == '-' || r == '.' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return r
		}
		return '_'
	}, key)
	return filepath.Join(openDir(), safe+".json")
}

// IsOpen reports whether the chat with this key runs in a pane or tab that
// jedkx-cli opened.
func IsOpen(key string) (Opened, bool) {
	if key == "" {
		return Opened{}, false
	}
	f := markerFile(key)
	b, err := os.ReadFile(f)
	if err != nil {
		return Opened{}, false
	}
	var o Opened
	if json.Unmarshal(b, &o) != nil || o.PID <= 0 || o.Start == 0 || started(o.PID) != o.Start {
		_ = os.Remove(f) // left behind by a closed window (its pid may run another program now)
		return Opened{}, false
	}
	return o, true
}

// claim marks key as the chat running in the tab of wrapper pid (from the tab
// hook): a new chat gets its marker once Claude knows its id, a renamed tab keeps
// a marker with its new title, and a chat that left the tab (/clear, /resume)
// loses its marker. The wrapper's own marker is left for it to remove.
func claim(key string, pid int, title, where string) {
	if key == "" || pid <= 0 || title == "" {
		return
	}
	start := started(pid)
	if start == 0 {
		return
	}
	f := markerFile(key)
	dropPID(pid, f) // that chat is no longer in this tab
	b, _ := json.Marshal(Opened{Key: key, PID: pid, Start: start, Title: title, Where: where})
	if os.MkdirAll(openDir(), 0o755) == nil {
		_ = os.WriteFile(f, b, 0o600)
	}
}

// dropPID removes the markers of process pid, except keep.
func dropPID(pid int, keep string) {
	entries, _ := os.ReadDir(openDir())
	for _, e := range entries {
		p := filepath.Join(openDir(), e.Name())
		if p == keep {
			continue
		}
		var o Opened
		if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &o) == nil && o.PID == pid {
			_ = os.Remove(p)
		}
	}
}

// mark writes the marker for this process; the returned func removes it and
// any marker the tab hook claimed for this process (a new chat, or after /clear).
func mark(key, title, where string) func() {
	pid := os.Getpid()
	done := func() { dropPID(pid, "") }
	if key == "" {
		return done
	}
	b, _ := json.Marshal(Opened{Key: key, PID: pid, Start: started(pid), Title: title, Where: where})
	if os.MkdirAll(openDir(), 0o755) == nil {
		_ = os.WriteFile(markerFile(key), b, 0o600)
	}
	return done
}

// OpenSessions reads current wrappers without modifying their markers.
func OpenSessions() []Opened {
	entries, _ := os.ReadDir(openDir())
	var sessions []Opened
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		var session Opened
		b, err := os.ReadFile(filepath.Join(openDir(), entry.Name()))
		if err != nil || json.Unmarshal(b, &session) != nil || session.PID <= 0 ||
			session.Start == 0 || started(session.PID) != session.Start {
			continue
		}
		if session.Key == "" {
			// Older wrappers stored the tool and id only in the marker filename.
			tool, id, ok := strings.Cut(strings.TrimSuffix(entry.Name(), ".json"), "_")
			if !ok || id == "" || (tool != "claude" && tool != "codex") {
				continue
			}
			session.Key = tool + ":" + id
		}
		sessions = append(sessions, session)
	}
	return sessions
}
