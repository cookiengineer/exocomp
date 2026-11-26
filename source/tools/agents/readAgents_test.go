package agents

import agents_roles "exocomp/agents"
import "os"
import "path/filepath"
import "strings"
import "testing"

const validReadAgentYAML = `
name: Test Reader
role: read-agent
description: test agent for readAgents
model: huihui_ai/Qwen3.8-abliterated:27b
prompt: |
  You are a test agent.
temperature: 0.5
allowed-programs:
  - go
allowed-images:
  - docker.io/library/golang:1.27
allowed-tools:
  - files.Read
`

func writeReadAgent(t *testing.T, playground string, filename string, content string) {

	t.Helper()

	dir := filepath.Join(playground, "agents")

	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("Cannot create agents folder: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, filename), []byte(content), 0644); err != nil {
		t.Fatalf("Cannot write agent file: %v", err)
	}

}

func TestReadAgents_MissingFolderIsNotAnError(t *testing.T) {

	tool := &Agents{
		Playground: t.TempDir(),
		Sandbox:    t.TempDir(),
	}

	if err := readAgents(tool); err != nil {
		t.Errorf("Expected %v to be nil", err)
	}

}

func TestReadAgents_LoadsValidAgent(t *testing.T) {

	playground := t.TempDir()
	writeReadAgent(t, playground, "read-agent.yaml", validReadAgentYAML)

	delete(agents_roles.Roles, "read-agent")
	t.Cleanup(func() {
		delete(agents_roles.Roles, "read-agent")
	})

	tool := &Agents{
		Playground: playground,
		Sandbox:    playground,
	}

	if err := readAgents(tool); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if agents_roles.Roles["read-agent"] == nil {
		t.Errorf("Expected the valid agent role to be registered")
	}

}

func TestReadAgents_RejectsInvalidAgentProperties(t *testing.T) {

	playground := t.TempDir()
	writeReadAgent(t, playground, "read-agent.yaml", strings.Replace(validReadAgentYAML, "description: test agent for readAgents", "description:", 1))

	delete(agents_roles.Roles, "read-agent")
	t.Cleanup(func() {
		delete(agents_roles.Roles, "read-agent")
	})

	tool := &Agents{
		Playground: playground,
		Sandbox:    playground,
	}

	err := readAgents(tool)

	if err == nil {
		t.Fatalf("Expected a validation error")
	}

	if strings.Contains(err.Error(), "Invalid agent") == false {
		t.Errorf("Expected an invalid agent error, got %v", err)
	}

	if agents_roles.Roles["read-agent"] != nil {
		t.Errorf("Expected the invalid agent role not to be registered")
	}

}
