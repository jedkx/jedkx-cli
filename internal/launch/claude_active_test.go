package launch

import "testing"

func TestActiveClaudeIDMatchesOnlyReportedSession(t *testing.T) {
	const sessions = `[{"sessionId":"editor-session","kind":"interactive"},{"sessionId":"other","kind":"background"}]`
	if !activeClaudeID([]byte(sessions), "editor-session") {
		t.Fatal("an active session from another client should be detected")
	}
	if activeClaudeID([]byte(sessions), "editor") || activeClaudeID([]byte("old CLI usage"), "editor-session") {
		t.Fatal("a partial ID or unsupported response must not block resume")
	}
}
