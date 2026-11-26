package agents

import "exocomp/schemas"
import "exocomp/types"
import "os"
import "path/filepath"
import "strings"
import "testing"

func TestAgents_List(t *testing.T) {

	playground, _ := os.MkdirTemp("/tmp", "exocomp-test-agents-*")
	sandbox := filepath.Join(playground, "agents")
	tool := NewAgents([]string{"List", "Roles"}, playground, sandbox, "huihui_ai/Qwen3.8-abliterated:27b", nil, false)

	if tool != nil {

		result1, err1 := tool.List()

		if result1 != "" {
			t.Errorf("Expected %s to be empty", result1)
		}

		if err1 == nil {
			t.Errorf("Expected %v to be not nil", err1)
		}

		agent := &types.Agent{
			Name:   "Coder",
			Role:   "coder",
			Status: "working",
		}

		if tool.SetAgent(agent) == false {
			t.Fatalf("Expected agent to be registered")
		}

		result2, err2 := tool.List()

		if err2 != nil {
			t.Errorf("Expected %v to be nil", err2)
		}

		if strings.Contains(result2, "agents.List: 1 agents were working for us.") == false {
			t.Errorf("Expected one agent to be listed, got %s", result2)
		}

		if strings.Contains(result2, "Name: \"Coder\", Type: coder, Status: working") == false {
			t.Errorf("Expected agent details, got %s", result2)
		}

	} else {
		t.Errorf("Expected tool to be not nil")
	}

	t.Cleanup(func() {

		if t.Failed() == true {
			t.Logf("Preserving folder %s for debugging.", playground)
		} else {
			os.RemoveAll(playground)
		}

	})

}

func TestAgents_Roles(t *testing.T) {

	playground, _ := os.MkdirTemp("/tmp", "exocomp-test-agents-*")
	sandbox := filepath.Join(playground, "agents")
	tool := NewAgents([]string{"List", "Roles"}, playground, sandbox, "huihui_ai/Qwen3.8-abliterated:27b", nil, false)

	if tool != nil {

		result, err := tool.Roles()

		if err != nil {
			t.Errorf("Expected %v to be nil", err)
		}

		if strings.Contains(result, "agents.Roles:") == false {
			t.Errorf("Expected roles header, got %s", result)
		}

		if strings.Contains(result, "Role: \"coder\"") == false {
			t.Errorf("Expected coder role to be available, got %s", result)
		}

		if strings.Contains(result, "Role: \"software-lead\"") == true {
			t.Errorf("Expected software-lead role to be excluded, got %s", result)
		}

		if strings.Contains(result, "Role: \"pentest-lead\"") == true {
			t.Errorf("Expected pentest-lead role to be excluded, got %s", result)
		}

	} else {
		t.Errorf("Expected tool to be not nil")
	}

	t.Cleanup(func() {

		if t.Failed() == true {
			t.Logf("Preserving folder %s for debugging.", playground)
		} else {
			os.RemoveAll(playground)
		}

	})

}

func TestAgents_Trace(t *testing.T) {

	tool := newTestAgents(t, "args")
	name := hireTestAgent(t, tool, "args")

	_, err0 := tool.await(name)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	result, err1 := tool.Trace(name, 20)

	if err1 != nil {
		t.Errorf("Expected %v to be nil", err1)
	}

	if strings.Contains(result, "agents.Trace:") == false {
		t.Errorf("Expected a trace header, got %s", result)
	}

	if strings.Contains(result, "args:") == false {
		t.Errorf("Expected the tool message in the trace, got %s", result)
	}

}

func TestAgents_Wait(t *testing.T) {

	tool := newTestAgents(t, "quit")
	name := hireTestAgent(t, tool, "quit")

	result, err0 := tool.Wait([]string{name}, "all", 60)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if strings.Contains(result, "agents.Wait:") == false {
		t.Errorf("Expected a wait header, got %s", result)
	}

	if strings.Contains(result, "Status: finished") == false {
		t.Errorf("Expected a finished agent, got %s", result)
	}

}

func TestAgents_WaitCall(t *testing.T) {

	tool := newTestAgents(t, "quit")
	name := hireTestAgent(t, tool, "quit")

	result, err0 := tool.Call("Wait", map[string]any{
		"names":           []any{name},
		"mode":            "all",
		"timeout_seconds": float64(60),
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if strings.Contains(result, "Status: finished") == false {
		t.Errorf("Expected a finished agent, got %s", result)
	}

}

func TestAgents_WaitTimeout(t *testing.T) {

	tool := newTestAgents(t, "hang")
	name := hireTestAgent(t, tool, "hang")

	result, err0 := tool.Wait([]string{name}, "any", 1)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if strings.Contains(result, "timed_out=true") == false {
		t.Errorf("Expected a timeout, got %s", result)
	}

	_, err1 := tool.Fire(name)

	if err1 != nil {
		t.Errorf("Expected %v to be nil", err1)
	}

}

func TestAgents_WaitUnknownAgent(t *testing.T) {

	tool := newTestAgents(t, "quit")

	_, err0 := tool.Wait([]string{"Missing Agent"}, "all", 0)

	if err0 == nil {
		t.Errorf("Expected an unknown agent to fail")
	}

}

func TestAgents_GetAgentSnapshot(t *testing.T) {

	tool := NewAgents([]string{"List"}, t.TempDir(), t.TempDir(), "model", nil, false)
	agent := &types.Agent{
		Name:     "Coder",
		Role:     "coder",
		Status:   "working",
		Messages: []*schemas.Message{{Role: "user", Content: "hello"}},
	}

	if tool.SetAgent(agent) == false {
		t.Fatalf("Expected agent to be registered")
	}

	snapshot := tool.GetAgentSnapshot("Coder")

	if snapshot == nil {
		t.Fatalf("Expected an agent snapshot")
	}

	if len(snapshot.Messages) != 1 || snapshot.Messages[0].Content != "hello" {
		t.Errorf("Expected a message snapshot, got %v", snapshot.Messages)
	}

	snapshot.Messages[0] = &schemas.Message{Role: "user", Content: "changed"}

	if agent.Messages[0].Content != "hello" {
		t.Errorf("Expected the snapshot to be independent from the live agent")
	}

	if tool.GetAgentSnapshot("Missing") != nil {
		t.Errorf("Expected a missing agent snapshot to be nil")
	}

}

func TestAgents_GetAgents(t *testing.T) {

	tool := NewAgents([]string{"List"}, t.TempDir(), t.TempDir(), "model", nil, false)

	tool.SetAgent(&types.Agent{
		Name:     "Tester",
		Role:     "tester",
		Status:   "finished",
		Messages: []*schemas.Message{{Role: "assistant", Content: "done"}},
	})
	tool.SetAgent(&types.Agent{
		Name:     "Coder",
		Role:     "coder",
		Status:   "working",
		Messages: []*schemas.Message{{Role: "user", Content: "hello"}},
	})

	agents := tool.GetAgents()

	if len(agents) != 2 {
		t.Fatalf("Expected two agents, got %d", len(agents))
	}

	if agents[0].Name != "Coder" || agents[1].Name != "Tester" {
		t.Errorf("Expected agents to be sorted, got %s and %s", agents[0].Name, agents[1].Name)
	}

	if len(agents[0].Messages) != 1 || agents[0].Messages[0].Content != "hello" {
		t.Errorf("Expected agent messages in the snapshot")
	}

}
