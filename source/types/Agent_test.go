package types

import "encoding/json"
import "slices"
import "strings"
import "testing"

func validTestAgent() *Agent {

	return &Agent{
		Harness: &Harness{
			Name:        "coder",
			Description: "Go implementation tool surface",
			AllowedPrograms: []string{
				"go",
				"gofmt",
			},
			AllowedImages: []string{
				"docker.io/library/golang:1.27",
			},
			AllowedTools: []string{
				"agents.Quit",
				"files.Read",
			},
		},
		Name:        "Peanut Coder",
		Description: "implements specifications into Go code",
		Role:        "coder",
		Model:       "huihui_ai/Qwen3.8-abliterated:27b",
		Prompt:      "You are an Exocomp robot.",
		Temperature: 0.5,
	}

}

func TestAgent_Validate(t *testing.T) {

	agent := validTestAgent()

	if err := agent.Validate(); err != nil {
		t.Errorf("Expected %v to be nil", err)
	}

	if agent.IsValid() == false {
		t.Errorf("Expected %v to be true", agent.IsValid())
	}

}

func TestAgent_Validate_RejectsInvalidProperties(t *testing.T) {

	tests := []struct {
		name   string
		mutate func(agent *Agent)
	}{
		{"empty name", func(agent *Agent) { agent.Name = "" }},
		{"invalid name", func(agent *Agent) { agent.Name = "Coder_1" }},
		{"empty description", func(agent *Agent) { agent.Description = "" }},
		{"empty role", func(agent *Agent) { agent.Role = "" }},
		{"invalid role", func(agent *Agent) { agent.Role = "Coder Role" }},
		{"empty model", func(agent *Agent) { agent.Model = "" }},
		{"invalid model", func(agent *Agent) { agent.Model = "model with spaces" }},
		{"empty prompt", func(agent *Agent) { agent.Prompt = "" }},
		{"temperature too low", func(agent *Agent) { agent.Temperature = -0.1 }},
		{"temperature too high", func(agent *Agent) { agent.Temperature = 1.1 }},
		{"nil harness", func(agent *Agent) { agent.Harness = nil }},
		{"empty harness name", func(agent *Agent) { agent.Harness.Name = "" }},
		{"empty harness description", func(agent *Agent) { agent.Harness.Description = "" }},
		{"empty program", func(agent *Agent) { agent.Harness.AllowedPrograms = []string{"go", ""} }},
		{"duplicate program", func(agent *Agent) { agent.Harness.AllowedPrograms = []string{"go", "go"} }},
		{"program with whitespace", func(agent *Agent) { agent.Harness.AllowedPrograms = []string{"go test"} }},
		{"empty image", func(agent *Agent) { agent.Harness.AllowedImages = []string{""} }},
		{"invalid tool", func(agent *Agent) { agent.Harness.AllowedTools = []string{"files.read"} }},
		{"tool without method", func(agent *Agent) { agent.Harness.AllowedTools = []string{"files"} }},
		{"duplicate tool", func(agent *Agent) { agent.Harness.AllowedTools = []string{"files.Read", "files.Read"} }},
	}

	for _, test := range tests {

		agent := validTestAgent()
		test.mutate(agent)

		if err := agent.Validate(); err == nil {
			t.Errorf("Expected %s to be invalid", test.name)
		}

	}

}

func TestUnmarshal_Agent(t *testing.T) {

	file := `
name:   "Peanut Hamper"
role:   pentester
model:  deepseek-v4-pro:cloud
prompt: |
  You are a C and C++ Pentest Expert
  running within an Agentic Environment
  and you help to develop exploits for
  Linux. Your preferred languages are
  C, CGo and Go.
temperature: 0.75
allowed-programs:
  - go
  - gofmt
  - gopls
allowed-tools:
  - files.Copy
  - files.Read
  - files.Stat
  - files.Write
`

	profile, err := ParseAgentProfile([]byte(file))

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	agent := NewAgentFromProfile(profile, nil)

	if agent == nil {
		t.Fatalf("Expected agent to be not nil")
	}

	if agent.Name != "Peanut Hamper" {
		t.Errorf("Expected agent.Name \"%s\" to be \"%s\"", agent.Name, "Peanut Hamper")
	}

	if agent.Role != "pentester" {
		t.Errorf("Expected agent.Role \"%s\" to be \"%s\"", agent.Role, "pentester")
	}

	if agent.Model != "deepseek-v4-pro:cloud" {
		t.Errorf("Expected agent.Model \"%s\" to be \"%s\"", agent.Model, "deepseek-v4-pro:cloud")
	}

	if !strings.HasPrefix(agent.Prompt, "You are a C and C++ Pentest Expert") || !strings.HasSuffix(agent.Prompt, "C, CGo and Go.") {
		t.Errorf("Expected agent.Prompt \"%s\"", agent.Prompt)
	}

	if agent.Temperature != 0.75 {
		t.Errorf("Expected agent.Temperature \"%.2f\" to be \"%.2f\"", agent.Temperature, 0.75)
	}

	if len(agent.AllowedPrograms) == 3 {

		if agent.AllowedPrograms[0] != "go" {
			t.Errorf("Expected agent.AllowedPrograms[0] \"%s\" to be \"%s\"", agent.AllowedPrograms[0], "go")
		}

		if agent.AllowedPrograms[1] != "gofmt" {
			t.Errorf("Expected agent.AllowedPrograms[1] \"%s\" to be \"%s\"", agent.AllowedPrograms[1], "gofmt")
		}

		if agent.AllowedPrograms[2] != "gopls" {
			t.Errorf("Expected agent.AllowedPrograms[2] \"%s\" to be \"%s\"", agent.AllowedPrograms[2], "gopls")
		}

	} else {
		t.Errorf("Expected %d agent.AllowedPrograms to be %d", len(agent.AllowedPrograms), 3)
	}

	if len(agent.AllowedTools) == 4 {

		if agent.AllowedTools[0] != "files.Copy" {
			t.Errorf("Expected agent.AllowedTools[0] \"%s\" to be \"%s\"", agent.AllowedTools[0], "files.Copy")
		}

		if agent.AllowedTools[1] != "files.Read" {
			t.Errorf("Expected agent.AllowedTools[1] \"%s\" to be \"%s\"", agent.AllowedTools[1], "files.Read")
		}

		if agent.AllowedTools[2] != "files.Stat" {
			t.Errorf("Expected agent.AllowedTools[0] \"%s\" to be \"%s\"", agent.AllowedTools[2], "files.Stat")
		}

		if agent.AllowedTools[3] != "files.Write" {
			t.Errorf("Expected agent.AllowedTools[0] \"%s\" to be \"%s\"", agent.AllowedTools[3], "files.Write")
		}

	} else {
		t.Errorf("Expected %d agent.AllowedTools to be %d", len(agent.AllowedTools), 4)
	}

}

func TestAgent_MarshalJSON_KeepsFlatCompatibility(t *testing.T) {

	agent := validTestAgent()

	data, err0 := json.Marshal(agent)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	var raw map[string]any
	err1 := json.Unmarshal(data, &raw)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if raw["model"] != "huihui_ai/Qwen3.8-abliterated:27b" {
		t.Errorf("Expected flat model field")
	}

	if raw["harness"] != "coder" {
		t.Errorf("Expected harness field %q, got %v", "coder", raw["harness"])
	}

	if _, ok := raw["allowed_tools"].([]any); ok == false {
		t.Errorf("Expected flat allowed_tools field")
	}

	var clone Agent
	err2 := json.Unmarshal(data, &clone)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if clone.Harness == nil {
		t.Fatalf("Expected harness to be restored")
	}

	if slices.Equal(clone.Harness.AllowedTools, agent.Harness.AllowedTools) == false {
		t.Errorf("Expected allowed tools to roundtrip")
	}

	if clone.Model != agent.Model {
		t.Errorf("Expected model to roundtrip")
	}

}

func TestAgent_UnmarshalJSON_LegacyFlat(t *testing.T) {

	data := []byte(`{
		"name": "Peanut Coder",
		"description": "implements specifications",
		"role": "coder",
		"model": "test-model",
		"prompt": "You are a test.",
		"temperature": 0.5,
		"allowed_programs": ["go"],
		"allowed_images": [],
		"allowed_tools": ["files.Read", "agents.Quit"]
	}`)

	agent := Agent{}
	err := json.Unmarshal(data, &agent)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if agent.Harness == nil {
		t.Fatalf("Expected harness to be synthesized")
	}

	if agent.Harness.Name != "coder" {
		t.Errorf("Expected harness name %q, got %q", "coder", agent.Harness.Name)
	}

	if slices.Equal(agent.Harness.AllowedPrograms, []string{"go"}) == false {
		t.Errorf("Expected allowed programs to be synthesized")
	}

	if slices.Equal(agent.Harness.AllowedTools, []string{"files.Read", "agents.Quit"}) == false {
		t.Errorf("Expected allowed tools to be synthesized")
	}

}

func TestAgent_UnmarshalJSON_NestedHarness(t *testing.T) {

	data := []byte(`{
		"name": "Peanut Coder",
		"role": "coder",
		"model": "test-model",
		"prompt": "You are a test.",
		"temperature": 0.5,
		"harness": {
			"name": "coder",
			"description": "Go implementation tool surface",
			"allowed_tools": ["files.Read"],
			"allowed_programs": ["go"]
		}
	}`)

	agent := Agent{}
	err := json.Unmarshal(data, &agent)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if agent.Harness == nil {
		t.Fatalf("Expected harness to be restored")
	}

	if agent.Harness.Description != "Go implementation tool surface" {
		t.Errorf("Expected nested harness description")
	}

	if slices.Equal(agent.Harness.AllowedTools, []string{"files.Read"}) == false {
		t.Errorf("Expected nested allowed tools")
	}

}
