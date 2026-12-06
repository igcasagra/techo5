package realtime

import "testing"

func TestGeminiStartsAFollowUpTurn(t *testing.T) {
	m := (&gemini{}).startOfSpeech()
	if len(m) != 1 {
		t.Fatalf("got %d messages", len(m))
	}
	if _, ok := m[0].(map[string]any)["realtimeInput"].(map[string]any)["activityStart"]; !ok {
		t.Fatal("no activityStart")
	}
}
