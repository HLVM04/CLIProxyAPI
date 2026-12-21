package executor

import (
	"strings"
	"testing"
)

// Opus 5.6 shares the Opus 5.5 API surface, so it must follow the same rules.
func TestClaudeOpus56FollowsOpus55Rules(t *testing.T) {
	for _, model := range []string{"claude-opus-5-5", "claude-opus-5-6", "claude-opus-5-6[1m]", "anthropic/claude-opus-5-6"} {
		if !isClaudeOpus55FamilyModel(model) {
			t.Errorf("isClaudeOpus55FamilyModel(%q) = false, want true", model)
		}
		if !claudeModelHasPerTurnEffort(model) {
			t.Errorf("claudeModelHasPerTurnEffort(%q) = false, want true", model)
		}
		if !claudeModelUsesProgressDisplay(model) {
			t.Errorf("claudeModelUsesProgressDisplay(%q) = false, want true", model)
		}
		if !isClaudePreservedThinkingModel(model) {
			t.Errorf("isClaudePreservedThinkingModel(%q) = false, want true", model)
		}
	}
	for _, model := range []string{"claude-opus-5", "claude-opus-5-7", "claude-opus-5-56", "claude-sonnet-5-6"} {
		if isClaudeOpus55FamilyModel(model) {
			t.Errorf("isClaudeOpus55FamilyModel(%q) = true, want false", model)
		}
	}

	betas := claudeCodeCLIBetas([]byte(`{"model":"claude-opus-5-6","thinking":{"type":"adaptive"}}`), nil, true)
	if !strings.Contains(betas, claudePerTurnControlBeta) {
		t.Fatalf("Opus 5.6 betas missing %s: %s", claudePerTurnControlBeta, betas)
	}
}
