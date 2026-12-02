package launch

import (
	"context"
	"encoding/json"
	"os/exec"
	"time"
)

// ClaudeSession is the read-only activity label from Claude's local session list.
type ClaudeSession struct {
	ID     string `json:"sessionId"`
	Name   string `json:"name"`
	CWD    string `json:"cwd"`
	Status string `json:"status"`
	Kind   string `json:"kind"`
}

// ClaudeActive asks Claude Code about sessions opened by any of its clients.
// Older clients without the noninteractive list still use jedkx's own markers.
func ClaudeActive(id, dir string) bool {
	if id == "" {
		return false
	}
	output, err := claudeSessions(dir)
	return err == nil && activeClaudeID(output, id)
}

func activeClaudeID(output []byte, id string) bool {
	var sessions []ClaudeSession
	if json.Unmarshal(output, &sessions) != nil {
		return false
	}
	for _, session := range sessions {
		if session.ID == id {
			return true
		}
	}
	return false
}

func claudeSessions(dir string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "agents", "--json")
	cmd.Dir = dir
	return cmd.Output()
}

// ClaudeSessions returns Claude Code's active interactive and background sessions.
func ClaudeSessions() ([]ClaudeSession, error) {
	out, err := claudeSessions("")
	if err != nil {
		return nil, err
	}
	var sessions []ClaudeSession
	if err := json.Unmarshal(out, &sessions); err != nil {
		return nil, err
	}
	return sessions, nil
}
