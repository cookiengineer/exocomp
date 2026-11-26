package types

import "exocomp/parsers/yaml"
import "strings"
import "testing"

func validTestAgent() *Agent {

	return &Agent{
		Name:        "Peanut Coder",
		Description: "implements specifications into Go code",
		Role:        "coder",
		Model:       "huihui_ai/Qwen3.8-abliterated:27b",
		Prompt:      "You are an Exocomp robot.",
		Temperature: 0.5,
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
		{"empty program", func(agent *Agent) { agent.AllowedPrograms = []string{"go", ""} }},
		{"duplicate program", func(agent *Agent) { agent.AllowedPrograms = []string{"go", "go"} }},
		{"program with whitespace", func(agent *Agent) { agent.AllowedPrograms = []string{"go test"} }},
		{"empty image", func(agent *Agent) { agent.AllowedImages = []string{""} }},
		{"invalid tool", func(agent *Agent) { agent.AllowedTools = []string{"files.read"} }},
		{"tool without method", func(agent *Agent) { agent.AllowedTools = []string{"files"} }},
		{"duplicate tool", func(agent *Agent) { agent.AllowedTools = []string{"files.Read", "files.Read"} }},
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

	agent := Agent{}
	err := yaml.Unmarshal([]byte(file), &agent)

	if err != nil {
		t.Errorf("Expected %v to be nil", err)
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
