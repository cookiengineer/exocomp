package engine

import "exocomp/schemas"
import "encoding/json"
import "io"
import net_http "net/http"
import "strings"
import "testing"

func shrinkTestToolCall(id string, name string, arguments string) schemas.ToolCall {

	return schemas.ToolCall{
		ID:   id,
		Type: "function",
		Function: schemas.ToolCallFunction{
			Name:         name,
			ArgumentsRaw: json.RawMessage(arguments),
		},
	}

}

func shrinkTestSession(messages []*schemas.Message) *Session {

	session := newTestSession()
	session.Agent.Messages = messages

	return session

}

func TestSession_ShrinkToolCalls_RemovesSupersededFailure(t *testing.T) {

	session := shrinkTestSession([]*schemas.Message{
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_1", "agents.Wait", `{"names":["Coder"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_1",
			ToolName:   "agents.Wait",
			Content:    "Error: agents.Wait: Agent \"Coder\" is still working ...",
		},
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_2", "agents.Wait", `{"names":["Coder"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_2",
			ToolName:   "agents.Wait",
			Content:    "agents.Wait: Coder finished.",
		},
		{
			Role:    "user",
			Content: "continue",
		},
	})

	session.shrinkToolCalls()

	messages := session.Agent.Messages

	if len(messages) != 3 {
		t.Fatalf("Expected 3 messages after shrinking, got %d", len(messages))
	}

	if messages[0].Role != "assistant" || len(messages[0].ToolCalls) != 1 {
		t.Fatalf("Expected the successful assistant message first, got %#v", messages[0])
	}

	if messages[0].ToolCalls[0].ID != "call_2" {
		t.Errorf("Expected successful tool call %q, got %q", "call_2", messages[0].ToolCalls[0].ID)
	}

	if messages[1].Role != "tool" || messages[1].ToolCallID != "call_2" {
		t.Errorf("Expected successful tool result, got %#v", messages[1])
	}

}

func TestSession_ShrinkToolCalls_KeepsAssistantContent(t *testing.T) {

	session := shrinkTestSession([]*schemas.Message{
		{
			Role:    "assistant",
			Content: "I will wait for the agent.",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_1", "agents.Wait", `{"names":["Coder"],"timeout_seconds":60}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_1",
			ToolName:   "agents.Wait",
			Content:    "Error: agents.Wait: Agent \"Coder\" is still working ...",
		},
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_2", "agents.Wait", `{"names":["Coder"],"timeout_seconds":60}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_2",
			ToolName:   "agents.Wait",
			Content:    "agents.Wait: Coder finished.",
		},
	})

	session.shrinkToolCalls()

	messages := session.Agent.Messages

	if len(messages) != 3 {
		t.Fatalf("Expected 3 messages after shrinking, got %d", len(messages))
	}

	if messages[0].Content != "I will wait for the agent." {
		t.Errorf("Expected assistant content to be preserved, got %q", messages[0].Content)
	}

	if len(messages[0].ToolCalls) != 0 {
		t.Errorf("Expected failed tool call to be removed from the assistant message")
	}

}

func TestSession_ShrinkToolCalls_KeepsDifferentArguments(t *testing.T) {

	session := shrinkTestSession([]*schemas.Message{
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_1", "agents.Wait", `{"names":["Coder"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_1",
			ToolName:   "agents.Wait",
			Content:    "Error: agents.Wait: Agent \"Coder\" is still working ...",
		},
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_2", "agents.Wait", `{"names":["Tester"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_2",
			ToolName:   "agents.Wait",
			Content:    "agents.Wait: Tester finished.",
		},
	})

	session.shrinkToolCalls()

	if len(session.Agent.Messages) != 4 {
		t.Errorf("Expected different arguments not to be pruned, got %d messages", len(session.Agent.Messages))
	}

}

type shrinkRequestTransport struct {
	request string
	body    string
}

func (transport *shrinkRequestTransport) RoundTrip(request *net_http.Request) (*net_http.Response, error) {

	payload, _ := io.ReadAll(request.Body)
	transport.request = string(payload)

	return &net_http.Response{
		StatusCode: net_http.StatusOK,
		Header:     make(net_http.Header),
		Body:       io.NopCloser(strings.NewReader(transport.body)),
		Request:    request,
	}, nil

}

func TestSession_InferChatCompletions_ShrinksBeforeRequest(t *testing.T) {

	session := shrinkTestSession([]*schemas.Message{
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_1", "agents.Wait", `{"names":["Coder"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_1",
			ToolName:   "agents.Wait",
			Content:    "Error: agents.Wait: Agent \"Coder\" is still working ...",
		},
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_2", "agents.Wait", `{"names":["Coder"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_2",
			ToolName:   "agents.Wait",
			Content:    "agents.Wait: Coder finished.",
		},
	})

	transport := &shrinkRequestTransport{
		body: `{"choices":[{"message":{"role":"assistant","content":"done"}}]}`,
	}

	session.client = &net_http.Client{Transport: transport}

	if err := session.inferChatCompletions(); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if strings.Contains(transport.request, "call_1") == true {
		t.Errorf("Expected the superseded tool call to be removed from the request")
	}

	if strings.Contains(transport.request, "still working") == true {
		t.Errorf("Expected the superseded tool error to be removed from the request")
	}

	if strings.Contains(transport.request, "call_2") == false {
		t.Errorf("Expected the successful tool call to remain in the request")
	}

}

func TestSession_ShrinkToolCalls_DoesNotPruneLaterFailure(t *testing.T) {

	session := shrinkTestSession([]*schemas.Message{
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_1", "agents.Wait", `{"names":["Coder"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_1",
			ToolName:   "agents.Wait",
			Content:    "agents.Wait: Coder finished.",
		},
		{
			Role: "assistant",
			ToolCalls: []schemas.ToolCall{
				shrinkTestToolCall("call_2", "agents.Wait", `{"names":["Coder"]}`),
			},
		},
		{
			Role:       "tool",
			ToolCallID: "call_2",
			ToolName:   "agents.Wait",
			Content:    "Error: agents.Wait: Agent \"Coder\" is still working ...",
		},
	})

	session.shrinkToolCalls()

	if len(session.Agent.Messages) != 4 {
		t.Errorf("Expected a later failure not to remove an earlier success, got %d messages", len(session.Agent.Messages))
	}

}
