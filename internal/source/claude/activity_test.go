package claude

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPendingToolOnlyShowsUnansweredMainConversationCalls(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	events := `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"a","name":"Bash"},{"type":"tool_use","id":"b","name":"Read"}]}}
{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"b"}]}}
{"type":"assistant","isSidechain":true,"message":{"content":[{"type":"tool_use","id":"c","name":"Write"}]}}
`
	if err := os.WriteFile(path, []byte(events), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := PendingTool(path); got != "Bash" {
		t.Fatalf("pending tool = %q, want Bash", got)
	}
	events += `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"a"}]}}
`
	if err := os.WriteFile(path, []byte(events), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := PendingTool(path); got != "" {
		t.Fatalf("pending tool after result = %q", got)
	}
}
