package launch

import (
	"context"
	"encoding/json"
	"os/exec"
	"time"
)

// ClaudeActive asks Claude Code about sessions opened by any of its clients.
// Older clients without the noninteractive list still use jedkx's own markers.
func ClaudeActive(id, dir string) bool {
	if id == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "claude", "agents", "--json")
	cmd.Dir = dir
	output, err := cmd.Output()
	return err == nil && activeClaudeID(output, id)
}

func activeClaudeID(output []byte, id string) bool {
	var sessions []struct {
		ID string `json:"sessionId"`
	}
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
