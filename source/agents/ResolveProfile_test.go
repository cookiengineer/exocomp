package agents

import "exocomp/types"
import net_url "net/url"
import "os"
import "path/filepath"
import "slices"
import "testing"

func TestResolveProfile_WithHarness(t *testing.T) {

	profile := &types.AgentProfile{
		Name:        "Test Coder",
		Description: "implements specifications",
		Role:        "coder",
		Harness:     "coder",
		Model:       "test-model",
		Prompt:      "You are a test coder.",
		Temperature: 0.5,
	}

	agent, err := ResolveProfile(profile)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if agent.Harness == nil || agent.Harness.Name != "coder" {
		t.Errorf("Expected harness %q", "coder")
	}

	if agent.Model != "test-model" {
		t.Errorf("Expected model %q, got %q", "test-model", agent.Model)
	}

	if slices.Contains(agent.Harness.AllowedTools, "files.Read") == false {
		t.Errorf("Expected coder harness tools")
	}

}

func TestResolveProfile_UnknownHarness(t *testing.T) {

	profile := &types.AgentProfile{
		Name:        "Test Coder",
		Description: "implements specifications",
		Role:        "coder",
		Harness:     "does-not-exist",
		Model:       "test-model",
		Prompt:      "You are a test coder.",
		Temperature: 0.5,
	}

	_, err := ResolveProfile(profile)

	if err == nil {
		t.Fatalf("Expected an unknown harness error")
	}

}

func TestNewAgent_LoadsRuntimeProfile(t *testing.T) {

	playground := t.TempDir()
	role := "test-runtime-profile"
	folder := filepath.Join(playground, ".exocomp", "agents")

	err0 := os.MkdirAll(folder, 0755)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	profile := `name: Test Runtime
description: test runtime profile
role: ` + role + `
harness: coder
model: test-model
prompt: You are a runtime test agent.
temperature: 0.5
`

	err1 := os.WriteFile(filepath.Join(folder, role+".yaml"), []byte(profile), 0644)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	t.Cleanup(func() {
		DeleteRole(role)
	})

	url, _ := net_url.Parse("http://localhost:11434/v1")
	config := types.NewConfig("Test Runtime", role, "", "", 0.0, playground, playground, url, false)
	agent := NewAgent(config)

	if agent == nil {
		t.Fatalf("Expected agent to be not nil")
	}

	if agent.Harness == nil || agent.Harness.Name != "coder" {
		t.Errorf("Expected harness %q", "coder")
	}

	if agent.Model != "test-model" {
		t.Errorf("Expected model %q, got %q", "test-model", agent.Model)
	}

	if slices.Contains(agent.Harness.AllowedTools, "files.Read") == false {
		t.Errorf("Expected coder harness tools")
	}

}

func TestResolveProfile_LegacyInlineFields(t *testing.T) {

	profile := &types.AgentProfile{
		Name:        "Test Legacy",
		Description: "legacy profile",
		Role:        "test-legacy",
		Model:       "test-model",
		Prompt:      "You are a legacy test.",
		Temperature: 0.5,
		AllowedTools: []string{
			"agents.Quit",
			"files.Read",
		},
		AllowedPrograms: []string{
			"go",
		},
	}

	agent, err := ResolveProfile(profile)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if agent.Harness == nil || agent.Harness.Name != "test-legacy" {
		t.Errorf("Expected a synthesized harness")
	}

	if slices.Equal(agent.Harness.AllowedPrograms, []string{"go"}) == false {
		t.Errorf("Expected legacy allowed programs")
	}

}
