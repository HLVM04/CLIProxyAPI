package executor

import (
	"strings"
	"testing"
)

// Opus 5.6 and Sonnet 5.6 share the 5.5 API surface, so they follow the same rules.
func TestClaude56ModelsFollow55Rules(t *testing.T) {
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

	for _, model := range []string{"claude-sonnet-5-5", "claude-sonnet-5-6", "claude-sonnet-5-6[1m]"} {
		if !isClaudeSonnet55FamilyModel(model) || isClaudeSonnet5Model(model) {
			t.Errorf("%q must be in the Sonnet 5.5 family, not Sonnet 5", model)
		}
		if !claudeModelHasPerTurnEffort(model) || !claudeModelUsesProgressDisplay(model) || !isClaudePreservedThinkingModel(model) {
			t.Errorf("%q must follow Sonnet 5.5 request rules", model)
		}
	}
	if !isClaudeSonnet5Model("claude-sonnet-5") || isClaudeSonnet55FamilyModel("claude-sonnet-5-7") {
		t.Error("Sonnet 5 and unknown Sonnet versions must keep their classification")
	}
	sonnetBetas := claudeCodeCLIBetas([]byte(`{"model":"claude-sonnet-5-6","thinking":{"type":"adaptive"}}`), nil, true)
	if !strings.Contains(sonnetBetas, claudeMidConvToolChangesBeta) {
		t.Fatalf("Sonnet 5.6 betas missing %s: %s", claudeMidConvToolChangesBeta, sonnetBetas)
	}

	betas := claudeCodeCLIBetas([]byte(`{"model":"claude-opus-5-6","thinking":{"type":"adaptive"}}`), nil, true)
	if !strings.Contains(betas, claudePerTurnControlBeta) {
		t.Fatalf("Opus 5.6 betas missing %s: %s", claudePerTurnControlBeta, betas)
	}
}
