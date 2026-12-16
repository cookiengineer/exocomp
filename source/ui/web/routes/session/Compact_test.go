package session

import "exocomp/engine"
import "exocomp/schemas"
import "exocomp/types"
import "encoding/json"
import "net/http"
import "net/http/httptest"
import net_url "net/url"
import "strings"
import "testing"

const routeCompactSummary = `## Objective
- Complete the task.

## Requirements
- Keep behavior.

## Decisions
- Use compaction.

## Work State
### Completed
- Added state.
### Active
- Testing route.
### Blocked
- (none)

## Next Move
1. Finish.

## Relevant Files
- ` + "`source/engine/Session.go`" + `: session loop.

## Important Context
- (none)`

func newCompactRouteSession(t *testing.T) (*engine.Session, *httptest.Server) {

	t.Helper()

	payload, _ := json.Marshal(map[string]any{
		"choices": []map[string]any{{
			"message": map[string]any{
				"role":    "assistant",
				"content": routeCompactSummary,
			},
		}},
	})

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		response.Write(payload)
	}))

	url, _ := net_url.Parse(server.URL + "/v1")

	config := types.NewConfig(
		"Software Lead",
		"software-lead",
		"test-model",
		"",
		0.0,
		t.TempDir(),
		t.TempDir(),
		url,
		false,
	)
	config.Providers["test-model"] = types.Provider{
		URL:           url,
		ContextLength: 128000,
	}

	session_engine := engine.NewSession(&types.Agent{
		Harness: &types.Harness{Name: "software-lead"},
		Name:    "Software Lead",
		Role:    "software-lead",
		Model:   "test-model",
		Messages: []*schemas.Message{
			{Role: "system", Content: "system"},
			{Role: "user", Content: "hello"},
		},
	}, config)

	return session_engine, server

}

func TestCompactRouteCompactsConversation(t *testing.T) {

	session_engine, server := newCompactRouteSession(t)
	defer server.Close()

	request := httptest.NewRequest(http.MethodPost, "/api/session/compact", strings.NewReader("{}"))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	Compact(session_engine, request, response)

	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	payload := make(map[string]any)
	err := json.Unmarshal(response.Body.Bytes(), &payload)

	if err != nil {
		t.Fatalf("Expected valid JSON, got %v", err)
	}

	if payload["compacted"] != true {
		t.Errorf("Expected compacted true, got %v", payload["compacted"])
	}

	if session_engine.Agent.Compaction == nil {
		t.Errorf("Expected session compaction state")
	}

}

func TestCompactRouteRejectsBusySession(t *testing.T) {

	session_engine, server := newCompactRouteSession(t)
	defer server.Close()

	session_engine.Waiting = true

	request := httptest.NewRequest(http.MethodPost, "/api/session/compact", strings.NewReader("{}"))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	Compact(session_engine, request, response)

	if response.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, response.Code)
	}

}

func TestCompactRouteRejectsGet(t *testing.T) {

	session_engine, server := newCompactRouteSession(t)
	defer server.Close()

	request := httptest.NewRequest(http.MethodGet, "/api/session/compact", nil)
	response := httptest.NewRecorder()

	Compact(session_engine, request, response)

	if response.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, response.Code)
	}

}
