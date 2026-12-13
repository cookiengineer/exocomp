package engine

import "exocomp/blueprints"
import "exocomp/types"
import net_url "net/url"
import "testing"

func TestSession_DefineHarnessAndAgent(t *testing.T) {

	playground := t.TempDir()
	harness_name := "test-session-harness"
	role := "test-session-worker"
	url, _ := net_url.Parse("http://localhost:11434/v1")
	config := types.NewConfig("Test Lead", "software-lead", "test-model", "", 0.0, playground, playground, url, false)
	store, err := blueprints.NewStore(playground)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	agent := store.NewAgent(config)

	if agent == nil {
		t.Fatalf("Expected agent to be not nil")
	}

	session := NewSession(agent, config)
	err0 := session.Capabilities.Grant([]types.Capability{{Type: types.CapabilityHarnessesDefine, Scope: harness_name}})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	session.InstallTools()

	err1 := session.CallTool("call_1", "harnesses", "Define", map[string]any{
		"name":          harness_name,
		"description":   "test session harness",
		"allowed_tools": []any{"agents.Quit", "files.Read"},
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if session.Blueprints.Harness(harness_name) == nil {
		t.Fatalf("Expected harness %q to be defined", harness_name)
	}

	err2 := session.CallTool("call_2", "agents", "Define", map[string]any{
		"role":        role,
		"description": "test session worker",
		"harness":     harness_name,
		"model":       "test-model",
		"prompt":      "You are a test session worker.",
		"temperature": 0.5,
	})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if session.Blueprints.Agent(role) == nil {
		t.Fatalf("Expected role %q to be defined", role)
	}

}

func TestSession_HarnessCapabilityMissing(t *testing.T) {

	playground := t.TempDir()
	url, _ := net_url.Parse("http://localhost:11434/v1")
	config := types.NewConfig("Test Lead", "software-lead", "test-model", "", 0.0, playground, playground, url, false)
	store, err := blueprints.NewStore(playground)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	agent := store.NewAgent(config)

	if agent == nil {
		t.Fatalf("Expected agent to be not nil")
	}

	session := NewSession(agent, config)
	session.Capabilities.Clear()
	session.InstallTools()

	err1 := session.CallTool("call_1", "harnesses", "Define", map[string]any{
		"name":          "test-session-missing-capability",
		"description":   "test session harness",
		"allowed_tools": []any{"agents.Quit"},
	})

	if err1 == nil {
		t.Fatalf("Expected a capability error")
	}

}
