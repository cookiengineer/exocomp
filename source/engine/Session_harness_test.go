package engine

import agents_roles "exocomp/agents"
import "exocomp/harnesses"
import "exocomp/types"
import net_url "net/url"
import "testing"

func TestSession_DefineHarnessAndAgent(t *testing.T) {

	playground := t.TempDir()
	harness_name := "test-session-harness"
	role := "test-session-worker"
	url, _ := net_url.Parse("http://localhost:11434/v1")
	config := types.NewConfig("Test Lead", "software-lead", "test-model", "", 0.0, playground, playground, url, false)
	agent := agents_roles.NewAgent(config)

	if agent == nil {
		t.Fatalf("Expected agent to be not nil")
	}

	session := NewSession(agent, config)
	err0 := session.Capabilities.Grant([]types.Capability{{Type: types.CapabilityHarnessesDefine, Scope: harness_name}})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	session.InstallTools()

	t.Cleanup(func() {
		harnesses.Delete(harness_name)
		agents_roles.DeleteRole(role)
	})

	err1 := session.CallTool("call_1", "harnesses", "Define", map[string]any{
		"name":          harness_name,
		"description":   "test session harness",
		"allowed_tools": []any{"agents.Quit", "files.Read"},
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if harnesses.Get(harness_name) == nil {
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

	if agents_roles.Roles[role] == nil {
		t.Fatalf("Expected role %q to be defined", role)
	}

}

func TestSession_HarnessCapabilityMissing(t *testing.T) {

	playground := t.TempDir()
	url, _ := net_url.Parse("http://localhost:11434/v1")
	config := types.NewConfig("Test Lead", "software-lead", "test-model", "", 0.0, playground, playground, url, false)
	agent := agents_roles.NewAgent(config)

	if agent == nil {
		t.Fatalf("Expected agent to be not nil")
	}

	session := NewSession(agent, config)
	session.Capabilities.Clear()
	session.InstallTools()

	err := session.CallTool("call_1", "harnesses", "Define", map[string]any{
		"name":          "test-session-missing-capability",
		"description":   "test session harness",
		"allowed_tools": []any{"agents.Quit"},
	})

	if err == nil {
		t.Fatalf("Expected a capability error")
	}

}
