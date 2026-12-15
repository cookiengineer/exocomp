package harness

import "exocomp/schemas"
import "encoding/json"
import "fmt"
import "net/http"
import "net/http/httptest"
import "sync"
import "time"

type MockLLM struct {
	Server       *httptest.Server
	scenario     *Scenario
	variables    map[string]string
	mutex        sync.Mutex
	agentScripts map[string][]Turn
	agentTurns   map[string]int
	agentRoles   map[string]string
	requests     []RecordedRequest
	notify       chan struct{}
	errors       []string
}

func NewMockLLM(scenario *Scenario) *MockLLM {

	mock := &MockLLM{
		scenario:     scenario,
		variables:    scenario.Variables,
		agentScripts: make(map[string][]Turn),
		agentTurns:   make(map[string]int),
		agentRoles:   make(map[string]string),
		requests:     make([]RecordedRequest, 0),
		notify:       make(chan struct{}, 1),
		errors:       make([]string, 0),
	}

	mock.Server = httptest.NewServer(http.HandlerFunc(mock.handle))

	return mock

}

func (mock *MockLLM) URL() string {
	return mock.Server.URL + "/v1"
}

func (mock *MockLLM) Close() {
	mock.Server.Close()
}

func (mock *MockLLM) Errors() []string {

	mock.mutex.Lock()
	defer mock.mutex.Unlock()

	return append([]string{}, mock.errors...)

}

func (mock *MockLLM) Requests() []RecordedRequest {

	mock.mutex.Lock()
	defer mock.mutex.Unlock()

	return append([]RecordedRequest{}, mock.requests...)

}

func (mock *MockLLM) RequestsForRole(role string) []RecordedRequest {

	result := make([]RecordedRequest, 0)

	for _, request := range mock.Requests() {

		if request.Role == role {
			result = append(result, request)
		}

	}

	return result

}

// WaitForRequests waits until at least count model requests have been
// recorded. It lets UX tests synchronise on backend activity without sleeps.
func (mock *MockLLM) WaitForRequests(count int, timeout time.Duration) error {

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	for {

		if len(mock.Requests()) >= count {
			return nil
		} else {

			select {

			case <-mock.notify:

			case <-deadline.C:
				return fmt.Errorf("harness.MockLLM: Timed out waiting for %d requests, got %d", count, len(mock.Requests()))

			}

		}

	}

}

func (mock *MockLLM) addError(format string, values ...any) {

	mock.mutex.Lock()
	mock.errors = append(mock.errors, fmt.Sprintf(format, values...))
	mock.mutex.Unlock()

}

func (mock *MockLLM) handle(response http.ResponseWriter, request *http.Request) {

	if request.URL.Path == "/v1/models" || request.URL.Path == "/models" {

		response.Header().Set("Content-Type", "application/json")
		response.Write([]byte(`{"object":"list","data":[{"id":"mock-model","object":"model","owned_by":"mock"}]}`))

	} else if request.URL.Path == "/v1/chat/completions" || request.URL.Path == "/chat/completions" {

		mock.handleChat(response, request)

	} else {
		http.NotFound(response, request)
	}

}

func (mock *MockLLM) handleChat(response http.ResponseWriter, request *http.Request) {

	chat_request := schemas.ChatRequest{}
	err0 := json.NewDecoder(request.Body).Decode(&chat_request)

	if err0 == nil {

		agent_name, role := identifyAgent(&chat_request)

		if agent_name == "" || role == "" {

			mock.addError("cannot identify agent from system prompt")
			http.Error(response, "cannot identify agent", http.StatusBadRequest)

		} else {

			turn, turn_index := mock.nextTurn(agent_name, role, &chat_request)
			resolved := resolveTurn(turn, &chat_request, mock.variables, agent_name)

			if resolved.DelayMS > 0 {
				time.Sleep(time.Duration(resolved.DelayMS) * time.Millisecond)
			}

			payload, err2 := mock.encodeResponse(agent_name, turn_index, resolved)

			if err2 == nil {

				response.Header().Set("Content-Type", "application/json")
				response.Write(payload)

			} else {

				mock.addError("cannot encode chat response: %s", err2.Error())
				http.Error(response, "cannot encode response", http.StatusInternalServerError)

			}

		}

	} else {

		mock.addError("cannot decode chat request: %s", err0.Error())
		http.Error(response, "invalid request", http.StatusBadRequest)

	}

}

func (mock *MockLLM) nextTurn(agent_name string, role string, request *schemas.ChatRequest) (Turn, int) {

	mock.mutex.Lock()
	defer mock.mutex.Unlock()

	scripts, ok := mock.agentScripts[agent_name]
	previous_role := mock.agentRoles[agent_name]

	if ok == false || previous_role != role {

		scripts = mock.scenario.LLM[role]
		mock.agentScripts[agent_name] = scripts
		mock.agentTurns[agent_name] = 0

	}

	mock.agentRoles[agent_name] = role

	turn_index := mock.agentTurns[agent_name]
	mock.agentTurns[agent_name] = turn_index + 1
	mock.requests = append(mock.requests, RecordedRequest{AgentName: agent_name, Role: role, Request: *request})

	select {

	case mock.notify <- struct{}{}:

	default:

	}

	turn := Turn{Content: "done"}

	if turn_index < len(scripts) {
		turn = scripts[turn_index]
	}

	return turn, turn_index

}

func (mock *MockLLM) encodeResponse(agent_name string, turn_index int, turn Turn) ([]byte, error) {

	tool_calls := make([]schemas.ToolCall, 0, len(turn.ToolCalls))

	for t, spec := range turn.ToolCalls {

		arguments, err1 := json.Marshal(spec.Arguments)

		if err1 == nil {

			tool_calls = append(tool_calls, schemas.ToolCall{
				ID:   fmt.Sprintf("call_%s_%d_%d", sanitizeID(agent_name), turn_index, t),
				Type: "function",
				Function: schemas.ToolCallFunction{
					Name:         spec.Name,
					ArgumentsRaw: arguments,
				},
			})

		} else {
			return nil, fmt.Errorf("harness.MockLLM: Cannot encode tool arguments for %s: %w", spec.Name, err1)
		}

	}

	finish_reason := "stop"

	if len(tool_calls) > 0 {
		finish_reason = "tool_calls"
	}

	chat_response := schemas.ChatResponse{
		ID:     fmt.Sprintf("chatcmpl_%s_%d", sanitizeID(agent_name), turn_index),
		Object: "chat.completion",
		Choices: []schemas.Choice{{
			Index: 0,
			Message: schemas.Message{
				Role:      "assistant",
				Content:   turn.Content,
				ToolCalls: tool_calls,
			},
			FinishReason: finish_reason,
		}},
		Usage: &schemas.Usage{
			PromptTokens:     1,
			CompletionTokens: 1,
			TotalTokens:      2,
		},
	}

	return json.Marshal(chat_response)

}
