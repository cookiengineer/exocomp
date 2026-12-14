package blueprints

import "exocomp/types"
import "os"
import "path/filepath"
import "strings"
import "testing"

func TestStore_LoadsBuiltins(t *testing.T) {

	store, err := NewStore(t.TempDir())

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if store.Agent("coder") == nil {
		t.Errorf("Expected the built-in coder agent")
	}

	if store.Harness("coder") == nil {
		t.Errorf("Expected the built-in coder harness")
	}

	if store.AgentSource("coder") != SourceBuiltin {
		t.Errorf("Expected the coder agent source to be builtin")
	}

	if store.IsBuiltinHarness("coder") == false {
		t.Errorf("Expected coder to be a built-in harness")
	}

}

func TestStore_LoadPlaygroundPrecedence(t *testing.T) {

	playground := t.TempDir()
	name := "test-load-precedence"

	if err := os.MkdirAll(filepath.Join(playground, "harnesses"), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if err := os.MkdirAll(filepath.Join(playground, ".exocomp", "harnesses"), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	project_yaml := "name: " + name + "\ndescription: project harness\nallowed-tools:\n  - agents.Quit\n"
	runtime_yaml := "name: " + name + "\ndescription: runtime harness\nallowed-tools:\n  - agents.Quit\n"

	if err := os.WriteFile(filepath.Join(playground, "harnesses", name+".yaml"), []byte(project_yaml), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if err := os.WriteFile(filepath.Join(playground, ".exocomp", "harnesses", name+".yaml"), []byte(runtime_yaml), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	store, err := NewStore(playground)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	harness := store.Harness(name)

	if harness == nil {
		t.Fatalf("Expected harness %q to be loaded", name)
	} else if harness.Description != "runtime harness" {
		t.Errorf("Expected runtime harness to win, got %q", harness.Description)
	} else if store.HarnessSource(name) != SourceRuntime {
		t.Errorf("Expected runtime source, got %q", store.HarnessSource(name))
	}

}

func TestStore_RejectsBuiltinHarnessOverride(t *testing.T) {

	playground := t.TempDir()

	if err := os.MkdirAll(filepath.Join(playground, "harnesses"), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	override := "name: coder\ndescription: overridden coder\nallowed-tools:\n  - agents.Quit\n"

	if err := os.WriteFile(filepath.Join(playground, "harnesses", "coder.yaml"), []byte(override), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	store, err := NewStore(playground)

	if err == nil {
		t.Fatalf("Expected a built-in override error")
	} else if strings.Contains(err.Error(), "Built-in") == false {
		t.Errorf("Expected a built-in error, got %v", err)
	}

	if store.Harness("coder").Description == "overridden coder" {
		t.Errorf("Expected the built-in coder harness to stay unchanged")
	}

}

func TestStore_ProjectAgentOverrideKeepsBuiltinIdentity(t *testing.T) {

	playground := t.TempDir()

	if err := os.MkdirAll(filepath.Join(playground, "agents"), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	profile := `name: Project Coder
description: project coder
role: coder
harness: coder
model: test-model
prompt: You are a project coder.
temperature: 0.5
`

	if err := os.WriteFile(filepath.Join(playground, "agents", "coder.yaml"), []byte(profile), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	store, err := NewStore(playground)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if store.AgentSource("coder") != SourceProject {
		t.Errorf("Expected project source, got %q", store.AgentSource("coder"))
	}

	if store.IsBuiltinAgent("coder") == false {
		t.Errorf("Expected the coder role to keep its built-in identity")
	}

}

func TestStore_RejectsProjectAndRuntimeCoordinatorHarnesses(t *testing.T) {

	for _, relative := range []string{filepath.Join("harnesses", "test-lead.yaml"), filepath.Join(".exocomp", "harnesses", "test-lead.yaml")} {

		playground := t.TempDir()

		if err := os.MkdirAll(filepath.Dir(filepath.Join(playground, relative)), 0755); err != nil {
			t.Fatalf("Expected %v to be nil", err)
		}

		harness := `name: test-lead
description: coordinator harness
allowed-tools:
  - agents.Hire
  - agents.Quit
`

		if err := os.WriteFile(filepath.Join(playground, relative), []byte(harness), 0644); err != nil {
			t.Fatalf("Expected %v to be nil", err)
		}

		store, err := NewStore(playground)

		if err == nil {
			t.Fatalf("Expected coordinator harness %q to be rejected", relative)
		} else if strings.Contains(err.Error(), "main session") == false {
			t.Errorf("Expected a main session error for %q, got %v", relative, err)
		}

		if store.Harness("test-lead") != nil {
			t.Errorf("Expected coordinator harness %q not to be registered", relative)
		}

	}

}

func TestStore_RejectsProjectCoordinatorAgent(t *testing.T) {

	playground := t.TempDir()

	if err := os.MkdirAll(filepath.Join(playground, "agents"), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	profile := `name: Team Lead
description: team lead worker
role: team-lead
harness: software-lead
model: test-model
prompt: You are a team lead worker.
temperature: 0.5
`

	if err := os.WriteFile(filepath.Join(playground, "agents", "team-lead.yaml"), []byte(profile), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	store, err := NewStore(playground)

	if err == nil {
		t.Fatalf("Expected coordinator harness agent to be rejected")
	} else if strings.Contains(err.Error(), "coordinator tools") == false {
		t.Errorf("Expected a coordinator tools error, got %v", err)
	}

	if store.Agent("team-lead") != nil {
		t.Errorf("Expected team-lead role not to be registered")
	}

}

func TestStore_RejectsCoordinatorRoleOverride(t *testing.T) {

	playground := t.TempDir()

	if err := os.MkdirAll(filepath.Join(playground, "agents"), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	profile := `name: Override Lead
description: overridden lead
role: software-lead
harness: coder
model: test-model
prompt: You are an overridden lead.
temperature: 0.5
`

	if err := os.WriteFile(filepath.Join(playground, "agents", "software-lead.yaml"), []byte(profile), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	store, err := NewStore(playground)

	if err == nil {
		t.Fatalf("Expected coordinator role override to be rejected")
	} else if strings.Contains(err.Error(), "main session") == false {
		t.Errorf("Expected a main session error, got %v", err)
	}

	agent := store.Agent("software-lead")

	if agent == nil || agent.Harness == nil || agent.Harness.Name != "software-lead" {
		t.Errorf("Expected built-in software-lead to stay unchanged")
	}

}

func TestStore_DefineAgentRejectsCoordinatorHarness(t *testing.T) {

	store, err := NewStore(t.TempDir())

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	profile := &types.AgentProfile{
		Name:        "Team Lead",
		Description: "team lead worker",
		Role:        "team-lead",
		Harness:     "software-lead",
		Model:       "test-model",
		Prompt:      "You are a team lead worker.",
		Temperature: 0.5,
	}

	err1 := store.DefineAgent(profile, false)

	if err1 == nil {
		t.Fatalf("Expected coordinator harness agent to be rejected")
	} else if strings.Contains(err1.Error(), "coordinator tools") == false {
		t.Errorf("Expected a coordinator tools error, got %v", err1)
	}

	if store.Agent("team-lead") != nil {
		t.Errorf("Expected team-lead role not to be registered")
	}

}

func TestStore_ValidateDelegation(t *testing.T) {

	store, err := NewStore(t.TempDir())

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	allowed := &types.Harness{
		Name:            "allowed",
		Description:     "coder restriction",
		AllowedTools:    []string{"agents.Quit", "files.Write", "agents.Quit"},
		AllowedPrograms: []string{"go"},
	}

	if err := store.ValidateDelegation(allowed); err != nil {
		t.Errorf("Expected %v to be nil", err)
	}

	rejected := &types.Harness{
		Name:         "rejected",
		Description:  "combined surface",
		AllowedTools: []string{"agents.Quit", "containers.Create", "requirements.DefineFunc"},
	}

	if err := store.ValidateDelegation(rejected); err == nil {
		t.Errorf("Expected a delegation error")
	} else if strings.Contains(err.Error(), "not a restriction") == false {
		t.Errorf("Expected a restriction error, got %v", err)
	}

}
