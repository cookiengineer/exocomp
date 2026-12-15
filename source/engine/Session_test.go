package engine

import "exocomp/schemas"
import "exocomp/tools/agents"
import "exocomp/tools/humans"
import "exocomp/types"
import "encoding/json"
import "fmt"
import "io"
import "math"
import "net/http"
import net_url "net/url"
import "strings"
import "sync"
import "testing"
import "time"

func newTestSession() *Session {

	url, _ := net_url.Parse("http://localhost:11434/v1")
	config := types.NewConfig("Test Agent", "software-lead", "test-model", "", 0.0, "/tmp/exocomp-test", "/tmp/exocomp-test", url, false)

	return &Session{
		Agent: &types.Agent{
			Model:    "test-model",
			Messages: make([]*schemas.Message, 0),
		},
		Config:   config,
		Console:  types.NewConsole(nil, nil, 0),
		Recovery: NewRecovery(config.Playground),
		Waiting:  false,
		client:   &http.Client{},
		mutex:    &sync.RWMutex{},
		adapters: make(map[string]types.Adapter),
		tools:    make(map[string]types.Tool),
		changes:  make(chan struct{}, 1),
	}

}

func TestNewSessionHasNoConsoleOutputSinks(t *testing.T) {

	url, _ := net_url.Parse("http://127.0.0.1:1/v1")
	config := &types.Config{
		Model:      "test-model",
		URL:        url,
		Playground: t.TempDir(),
	}
	agent := &types.Agent{
		Name:  "Test Agent",
		Role:  "software-lead",
		Model: "test-model",
	}

	session := NewSession(agent, config)

	if session.Console.Stdout != nil {
		t.Errorf("Expected no console stdout")
	}

	if session.Console.Stderr != nil {
		t.Errorf("Expected no console stderr")
	}

	session.Console.Error("api failed")

	if len(session.Console.Messages) == 0 {
		t.Errorf("Expected the console message to be recorded")
	}

}

type stubAgentsTool struct {
	callCount int
}

func (tool *stubAgentsTool) Name() string {
	return "agents"
}

func (tool *stubAgentsTool) Call(method string, arguments map[string]any) (string, error) {

	tool.callCount++

	if method == "Wait" {
		return "", fmt.Errorf("agents.Wait: Agent \"X\" is still working ...")
	}

	return "ok", nil

}

func (tool *stubAgentsTool) GetContent(id string) (any, error) {
	return nil, fmt.Errorf("stubAgentsTool.GetContent: nope")
}

func (tool *stubAgentsTool) GetContentIdentifiers() []string {
	return []string{}
}

func (tool *stubAgentsTool) HasMethod(method string) bool {
	return method == "Wait"
}

func (tool *stubAgentsTool) Schemas() []schemas.Tool {
	return []schemas.Tool{}
}

type mockTransport struct {
	calls int
}

func (transport *mockTransport) RoundTrip(request *http.Request) (*http.Response, error) {

	transport.calls++

	body := `{"choices":[{"message":{"role":"assistant","content":"done"}}]}`

	return &http.Response{
		StatusCode: 200,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil

}

func TestSession_GetTool_NoDot(t *testing.T) {

	session := newTestSession()
	session.SetTool(&stubAgentsTool{})

	result := session.GetTool("agentsList")

	if result != nil {
		t.Errorf("Expected %v to be nil", result)
	}

}

func TestSession_ReceiveChatResponse_NoWaitPollingLoop(t *testing.T) {

	session := newTestSession()
	stub := &stubAgentsTool{}
	transport := &mockTransport{}

	session.SetTool(stub)
	session.client = &http.Client{Transport: transport}

	response := schemas.Message{
		Role:    "assistant",
		Content: "I will wait for the agent now.",
		ToolCalls: []schemas.ToolCall{{
			ID:   "call_1",
			Type: "function",
			Function: schemas.ToolCallFunction{
				Name:         "agents.Wait",
				ArgumentsRaw: json.RawMessage(`{"name":"X"}`),
			},
		}},
	}

	err0 := session.ReceiveChatResponse(response)

	if err0 != nil {
		t.Errorf("Expected %v to be nil", err0)
	}

	if stub.callCount != 1 {
		t.Errorf("Expected the Wait tool to be called exactly once, got %d", stub.callCount)
	}

	if transport.calls != 1 {
		t.Errorf("Expected exactly one follow-up inference, got %d", transport.calls)
	}

}

type mockUsageTransport struct {
	body string
}

func (transport *mockUsageTransport) RoundTrip(request *http.Request) (*http.Response, error) {

	return &http.Response{
		StatusCode: 200,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(transport.body)),
	}, nil

}

func newDeepSeekTestSession() *Session {

	session := newTestSession()

	url, _ := net_url.Parse("https://api.deepseek.com")

	session.Config = &types.Config{
		URL: url,
		Providers: map[string]types.Provider{
			"deepseek-v4-pro": {
				URL:   url,
				Alias: "deepseek-v4-pro",
				Pricing: types.Pricing{
					InputPrice:       1.32,
					OutputPrice:      3.96,
					CachedInputPrice: 0.044,
				},
			},
		},
	}

	session.Agent.Model = "deepseek-v4-pro"

	return session

}

func TestSession_InferChatCompletions_TracksTokensAndCost(t *testing.T) {

	session := newDeepSeekTestSession()

	body := `{"choices":[{"message":{"role":"assistant","content":"done","reasoning_content":"thinking..."}}],"usage":{"prompt_tokens":100,"completion_tokens":50,"total_tokens":150,"prompt_tokens_details":{"cached_tokens":20},"completion_tokens_details":{"reasoning_tokens":40}}}`

	session.client = &http.Client{
		Transport: &mockUsageTransport{
			body: body,
		},
	}

	err0 := session.inferChatCompletions()

	if err0 != nil {
		t.Errorf("Expected %v to be nil", err0)
	}

	usage := session.Agent.ContextUsage

	if usage.Tokens != 100 {
		t.Errorf("Expected Tokens %d to be %d", usage.Tokens, 100)
	}

	if usage.PromptTokens != 100 {
		t.Errorf("Expected PromptTokens %d to be %d", usage.PromptTokens, 100)
	}

	if usage.CompletionTokens != 50 {
		t.Errorf("Expected CompletionTokens %d to be %d", usage.CompletionTokens, 50)
	}

	if usage.TotalTokens != 150 {
		t.Errorf("Expected TotalTokens %d to be %d", usage.TotalTokens, 150)
	}

	expected := (float64(20)*0.044 + float64(80)*1.32 + float64(50)*3.96) / 1000000.0

	if math.Abs(usage.Cost-expected) > 0.000000001 {
		t.Errorf("Expected Cost %v to be %v", usage.Cost, expected)
	}

	last := session.GetLastMessage()

	if last == nil {
		t.Fatalf("Expected a last message to be appended")
	}

	if last.ReasoningContent != "thinking..." {
		t.Errorf("Expected ReasoningContent %q to be %q", last.ReasoningContent, "thinking...")
	}

}

func TestSession_ChangesNotifyToolCalls(t *testing.T) {

	session := newTestSession()
	session.SetTool(&stubAgentsTool{})

	err := session.CallTool("call_1", "agents", "Wait", map[string]any{})

	if err != nil {

		select {
		case <-session.Changes():
		case <-time.After(100 * time.Millisecond):
			t.Errorf("Expected a session change notification")
		}

	} else {
		t.Errorf("Expected stub tool call to fail")
	}

}

func TestSession_CallTool_HumansAnswer_NoPanic(t *testing.T) {

	session := newTestSession()
	tool := humans.NewHumans([]string{"Ask", "Choose"}, ".", ".")
	session.SetTool(tool)

	done := make(chan struct{})

	go func() {
		_, _ = tool.Ask("What is your name?")
		close(done)
	}()

	deadline := time.Now().Add(1 * time.Second)

	for time.Now().Before(deadline) {

		if len(tool.Snapshot()) > 0 {
			break
		}

		time.Sleep(5 * time.Millisecond)

	}

	err := session.CallTool("", "humans", "Answer", map[string]any{
		"question": "What is your name?",
		"answer":   "Alice",
	})

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatalf("Expected Ask to return after the answer")
	}

}

func TestSession_InstallAgentsMarksRestoredWorkingAsFailed(t *testing.T) {

	session := newTestSession()
	tool := agents.NewAgents([]string{"List"}, session.Config.Playground, session.Config.Sandbox, "test-model", nil, false)
	session.SetTool(tool)
	session.InstallAgents([]*types.Agent{{Name: "Test Agent", Role: "coder", Status: "working"}})

	agent := tool.GetAgent("Test Agent")

	if agent == nil {
		t.Fatalf("Expected restored agent to be installed")
	} else if agent.Status != "failed" {
		t.Errorf("Expected restored working agent to be failed, got %q", agent.Status)
	} else if agent.FinishedAt.Time.IsZero() == true {
		t.Errorf("Expected restored agent to have a finished timestamp")
	}

}

type schemaStubAgentsTool struct {
	*stubAgentsTool
}

func (tool *schemaStubAgentsTool) Schemas() []schemas.Tool {

	return []schemas.Tool{
		{
			Type: "function",
			Function: schemas.ToolFunction{
				Name: "agents.Wait",
			},
		},
	}

}

type sequenceTransport struct {
	bodies   []string
	requests []schemas.ChatRequest
	index    int
}

func (transport *sequenceTransport) RoundTrip(request *http.Request) (*http.Response, error) {

	body_bytes, _ := io.ReadAll(request.Body)
	request.Body.Close()

	parsed := schemas.ChatRequest{}
	_ = json.Unmarshal(body_bytes, &parsed)
	transport.requests = append(transport.requests, parsed)

	body := `{"choices":[{"message":{"role":"assistant","content":"done"}}]}`

	if transport.index < len(transport.bodies) {
		body = transport.bodies[transport.index]
	}

	transport.index++

	return &http.Response{
		StatusCode: 200,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil

}

func TestSession_InferChatCompletions_PreservesCanonicalHistory(t *testing.T) {

	session := newDeepSeekTestSession()
	stub := &schemaStubAgentsTool{stubAgentsTool: &stubAgentsTool{}}
	session.SetTool(stub)
	session.Agent.Messages = []*schemas.Message{
		{
			Role:    "user",
			Content: "wait for X",
		},
	}

	tool_call_body := `{"choices":[{"message":{"role":"assistant","content":"","tool_calls":[{"id":"call_1","type":"function","function":{"name":"agents_Wait","arguments":"{\"name\":\"X\"}"}}]}}]}`

	transport := &sequenceTransport{
		bodies: []string{tool_call_body},
	}

	session.client = &http.Client{Transport: transport}

	err0 := session.inferChatCompletions()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	if len(transport.requests) != 2 {
		t.Fatalf("Expected 2 requests, got %d", len(transport.requests))
	}

	second := transport.requests[1]

	found_tool_schema := false
	found_assistant_call := false
	found_tool_result := false

	for _, tool := range second.Tools {
		if tool.Function.Name == "agents_Wait" {
			found_tool_schema = true
		}
	}

	for _, message := range second.Messages {

		if message.Role == "assistant" && len(message.ToolCalls) > 0 {

			if message.ToolCalls[0].Function.Name == "agents_Wait" {
				found_assistant_call = true
			}

		} else if message.Role == "tool" && message.ToolCallID == "call_1" {

			if message.ToolName == "agents_Wait" {
				found_tool_result = true
			}

		}

	}

	if found_tool_schema == false {
		t.Errorf("Expected outbound request tools to use %q", "agents_Wait")
	}

	if found_assistant_call == false {
		t.Errorf("Expected outbound assistant tool call to use %q", "agents_Wait")
	}

	if found_tool_result == false {
		t.Errorf("Expected outbound tool result name to use %q", "agents_Wait")
	}

	history_tool_call := false
	history_tool_result := false

	for _, message := range session.Agent.Messages {

		if message.Role == "assistant" && len(message.ToolCalls) > 0 {
			if message.ToolCalls[0].Function.Name != "agents.Wait" {
				t.Errorf("Expected stored tool call name %q, got %q", "agents.Wait", message.ToolCalls[0].Function.Name)
			} else {
				history_tool_call = true
			}
		} else if message.Role == "tool" && message.ToolCallID == "call_1" {
			if message.ToolName != "agents.Wait" {
				t.Errorf("Expected stored tool result name %q, got %q", "agents.Wait", message.ToolName)
			} else {
				history_tool_result = true
			}
		}

	}

	if history_tool_call == false {
		t.Errorf("Expected stored assistant tool call")
	}

	if history_tool_result == false {
		t.Errorf("Expected stored tool result")
	}

}

func TestSession_InstallAdapters_DetectsByURL(t *testing.T) {

	session := newTestSession()
	url, _ := net_url.Parse("https://api.deepseek.com")
	session.Config = &types.Config{URL: url}
	session.Agent.Model = "custom-deepseek-model"

	session.InstallAdapters()

	if session.GetAdapter("deepseek") == nil {
		t.Errorf("Expected DeepSeek adapter to be installed by URL")
	}

}

func TestSession_normalizeMessage(t *testing.T) {

	session := newDeepSeekTestSession()
	input := &schemas.Message{
		Role:     "assistant",
		ToolName: "files_Read",
		ToolCalls: []schemas.ToolCall{
			{
				ID:   "call_1",
				Type: "function",
				Function: schemas.ToolCallFunction{
					Name:         "files_Read",
					ArgumentsRaw: []byte(`{}`),
				},
			},
		},
	}

	normalized := session.normalizeMessage(input)

	if input.ToolName != "files_Read" {
		t.Errorf("Expected input ToolName to stay unchanged, got %q", input.ToolName)
	}

	if input.ToolCalls[0].Function.Name != "files_Read" {
		t.Errorf("Expected input tool call name to stay unchanged, got %q", input.ToolCalls[0].Function.Name)
	}

	if normalized.ToolName != "files.Read" {
		t.Errorf("Expected normalized ToolName %q, got %q", "files.Read", normalized.ToolName)
	}

	if normalized.ToolCalls[0].Function.Name != "files.Read" {
		t.Errorf("Expected normalized tool call name %q, got %q", "files.Read", normalized.ToolCalls[0].Function.Name)
	}

}

func TestRestoreSession_NormalizesLegacyToolNames(t *testing.T) {

	url, _ := net_url.Parse("https://api.deepseek.com")
	config := &types.Config{
		Playground: t.TempDir(),
		Sandbox:    t.TempDir(),
		URL:        url,
		Providers: map[string]types.Provider{
			"deepseek-v4-pro": {
				URL:   url,
				Alias: "deepseek-v4-pro",
			},
		},
	}

	backup := Session{
		Agent: &types.Agent{
			Model: "deepseek-v4-pro",
			Messages: []*schemas.Message{
				{
					Role:     "assistant",
					ToolName: "files_Read",
					ToolCalls: []schemas.ToolCall{
						{
							ID:   "call_1",
							Type: "function",
							Function: schemas.ToolCallFunction{
								Name:         "files_Read",
								ArgumentsRaw: []byte(`{}`),
							},
						},
					},
				},
				{
					Role:       "tool",
					ToolCallID: "call_1",
					ToolName:   "files_Read",
					Content:    "ok",
				},
			},
		},
	}

	restored := RestoreSession(t.TempDir(), backup, config)

	if restored.Agent.Messages[0].ToolName != "files.Read" {
		t.Errorf("Expected restored ToolName %q, got %q", "files.Read", restored.Agent.Messages[0].ToolName)
	}

	if restored.Agent.Messages[0].ToolCalls[0].Function.Name != "files.Read" {
		t.Errorf("Expected restored tool call name %q, got %q", "files.Read", restored.Agent.Messages[0].ToolCalls[0].Function.Name)
	}

	if restored.Agent.Messages[1].ToolName != "files.Read" {
		t.Errorf("Expected restored tool result name %q, got %q", "files.Read", restored.Agent.Messages[1].ToolName)
	}

}
