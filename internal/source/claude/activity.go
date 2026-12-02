package claude

import (
	"encoding/json"

	"github.com/jedkx/jedkx-cli/internal/source"
)

// PendingTool returns a recent main-conversation tool with no recorded result.
func PendingTool(path string) string {
	pending := map[string]string{}
	var ids []string
	for _, line := range source.LastLines(path, 128*1024) {
		var event struct {
			Type        string `json:"type"`
			IsSidechain bool   `json:"isSidechain"`
			Message     struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(line, &event) != nil || event.IsSidechain ||
			(event.Type != "assistant" && event.Type != "user") {
			continue
		}
		var blocks []struct {
			Type    string `json:"type"`
			ID      string `json:"id"`
			Name    string `json:"name"`
			ToolUse string `json:"tool_use_id"`
		}
		_ = json.Unmarshal(event.Message.Content, &blocks)
		hasResult := false
		for _, block := range blocks {
			switch {
			case event.Type == "assistant" && block.Type == "tool_use" && block.ID != "":
				pending[block.ID] = block.Name
				ids = append(ids, block.ID)
			case event.Type == "user" && block.Type == "tool_result":
				hasResult = true
				delete(pending, block.ToolUse)
			}
		}
		if event.Type == "user" && !hasResult {
			clear(pending)
			ids = ids[:0]
		}
	}
	for i := len(ids) - 1; i >= 0; i-- {
		if name := pending[ids[i]]; name != "" {
			return source.CleanText(name, 24)
		}
	}
	return ""
}
