package agents

import agents_roles "exocomp/agents"
import "exocomp/harnesses"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import net_url "net/url"
import "os"
import "path/filepath"
import "strings"
import "testing"

func TestAgents_Define(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	role := "test-recon-worker"
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Define"}, playground, sandbox, "test-model", url, false)

	t.Cleanup(func() {
		agents_roles.DeleteRole(role)
	})

	result, err0 := tool.Define(
		role,
		"Test Recon",
		"carries out reconnaissance",
		"coder",
		"test-model",
		"You are a reconnaissance worker.",
		0.5,
		false,
	)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if strings.Contains(result, "agents.Define:") == false {
		t.Errorf("Expected a define report, got %s", result)
	}

	agent := agents_roles.Roles[role]

	if agent == nil {
		t.Fatalf("Expected role %q to be registered", role)
	}

	if agent.Harness == nil || agent.Harness.Name != "coder" {
		t.Errorf("Expected harness %q", "coder")
	}

	if agent.Model != "test-model" {
		t.Errorf("Expected model %q, got %q", "test-model", agent.Model)
	}

	if agent.Temperature != 0.5 {
		t.Errorf("Expected temperature %v, got %v", 0.5, agent.Temperature)
	}

	path := filepath.Join(playground, ".exocomp", "agents", role+".yaml")

	if _, err1 := os.Stat(path); os.IsNotExist(err1) == true {
		t.Errorf("Expected agent profile file to exist")
	}

}

func TestAgents_DefineReloadsFromDisk(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	role := "test-reload-worker"
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Define"}, playground, sandbox, "test-model", url, false)

	t.Cleanup(func() {
		agents_roles.DeleteRole(role)
	})

	_, err0 := tool.Define(role, "Test Reload", "reloadable profile", "coder", "test-model", "You are a reloadable worker.", 0.5, false)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	agents_roles.DeleteRole(role)

	if agents_roles.Roles[role] != nil {
		t.Fatalf("Expected the role to be unregistered")
	}

	err1 := agents_roles.LoadPlayground(playground)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	agent := agents_roles.Roles[role]

	if agent == nil {
		t.Fatalf("Expected the role to reload from disk")
	} else if agent.Harness == nil || agent.Harness.Name != "coder" {
		t.Errorf("Expected harness %q", "coder")
	}

}

func TestAgents_Remove(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	role := "test-remove-worker"
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Define", "Remove"}, playground, sandbox, "test-model", url, false)

	_, err0 := tool.Define(role, "Test Remove", "removable profile", "coder", "test-model", "You are a removable worker.", 0.5, false)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	result, err1 := tool.Remove(role)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if strings.Contains(result, "agents.Remove:") == false {
		t.Errorf("Expected a remove report, got %s", result)
	}

	if agents_roles.Roles[role] != nil {
		t.Errorf("Expected role %q to be removed", role)
	}

	path := filepath.Join(playground, ".exocomp", "agents", role+".yaml")

	if _, err2 := os.Stat(path); os.IsNotExist(err2) == false {
		t.Errorf("Expected agent profile file to be removed")
	}

}

func TestAgents_RemoveRejectsBuiltinRole(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Remove"}, playground, sandbox, "test-model", url, false)

	_, err := tool.Remove("coder")

	if err == nil {
		t.Fatalf("Expected a built-in role error")
	}

}

func TestAgents_DefineRejectsBuiltinRole(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Define"}, playground, sandbox, "test-model", url, false)

	_, err := tool.Define("coder", "Coder", "test", "coder", "test-model", "You are a coder.", 0.5, false)

	if err == nil {
		t.Fatalf("Expected a built-in role error")
	}

}

func TestAgents_DefineRejectsCoordinatorRole(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Define"}, playground, sandbox, "test-model", url, false)

	_, err := tool.Define("software-lead", "Lead", "test", "coder", "test-model", "You are a lead.", 0.5, false)

	if err == nil {
		t.Fatalf("Expected a coordinator role error")
	}

}

func TestAgents_DefineRejectsCoordinatorHarness(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Define"}, playground, sandbox, "test-model", url, false)

	_, err := tool.Define("test-coordinator-harness-worker", "Test", "test", "software-lead", "test-model", "You are a test.", 0.5, false)

	if err == nil {
		t.Fatalf("Expected a coordinator harness error")
	}

}

func TestAgents_DefineRejectsUnknownHarness(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	url, _ := net_url.Parse("http://localhost:11434/v1")
	tool := NewAgents([]string{"Define"}, playground, sandbox, "test-model", url, false)

	_, err := tool.Define("test-unknown-harness", "Test", "test", "does-not-exist", "test-model", "You are a test.", 0.5, false)

	if err == nil {
		t.Fatalf("Expected an unknown harness error")
	}

}

func TestAgents_HireRequiresHarnessCapabilities(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "work")
	harness_name := "test-required-capabilities"
	role := "test-required-capabilities-worker"
	url, _ := net_url.Parse("http://localhost:11434/v1")

	harness := &types.Harness{
		Name:        harness_name,
		Description: "test harness with required capabilities",
		AllowedTools: []string{
			"agents.Quit",
		},
		RequiredCapabilities: []types.Capability{
			{Type: types.CapabilityNetworkConnect, Scope: "example.com"},
		},
	}

	if harnesses.Set(harness_name, harness) == false {
		t.Fatalf("Expected harness to be registered")
	}

	harnesses.SetSource(harness_name, "runtime")

	profile := &types.AgentProfile{
		Name:        "Test Worker",
		Description: "test worker",
		Role:        role,
		Harness:     harness_name,
		Model:       "test-model",
		Prompt:      "You are a test worker.",
		Temperature: 0.5,
	}

	agent, err0 := agents_roles.ResolveProfile(profile)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if agents_roles.SetRole(role, agent) == false {
		t.Fatalf("Expected role to be registered")
	}

	agents_roles.SetRoleSource(role, "runtime")

	t.Cleanup(func() {
		harnesses.Delete(harness_name)
		agents_roles.DeleteRole(role)
	})

	tool := NewAgents([]string{"Hire"}, playground, sandbox, "test-model", url, false)

	_, err1 := tool.Hire(role, "test task", ".")

	if err1 == nil {
		t.Fatalf("Expected a missing capability error")
	}

	if strings.Contains(err1.Error(), "requires capabilities") == false {
		t.Errorf("Expected a required capabilities error, got %v", err1)
	}

}

func TestMissingHarnessCapabilities(t *testing.T) {

	harness := &types.Harness{
		Name:        "test",
		Description: "test harness",
		AllowedTools: []string{
			"agents.Quit",
		},
		RequiredCapabilities: []types.Capability{
			{Type: types.CapabilityNetworkConnect, Scope: "example.com"},
		},
	}

	missing, err0 := missingHarnessCapabilities(harness, utils_capabilities.NewSet())

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if len(missing) != 1 {
		t.Fatalf("Expected one missing capability, got %d", len(missing))
	}

	set := utils_capabilities.NewSet()
	err1 := set.Grant([]types.Capability{{Type: types.CapabilityNetworkConnect, Scope: "example.com"}})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	missing2, err2 := missingHarnessCapabilities(harness, set)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if len(missing2) != 0 {
		t.Errorf("Expected no missing capabilities, got %d", len(missing2))
	}

}
