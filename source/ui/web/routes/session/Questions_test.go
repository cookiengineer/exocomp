package session

import "exocomp/engine"
import "exocomp/tools/humans"
import "exocomp/types"
import "encoding/json"
import "net/http"
import "net/http/httptest"
import "strings"
import "testing"
import "time"

func newQuestionsRouteSession(t *testing.T) (*engine.Session, *humans.Humans) {

	t.Helper()

	config := types.NewConfig(
		"Software Lead",
		"software-lead",
		"test-model",
		"",
		0.0,
		t.TempDir(),
		t.TempDir(),
		nil,
		false,
	)

	session := engine.NewSession(&types.Agent{
		Harness: &types.Harness{
			Name:         "software-lead",
			AllowedTools: []string{"humans.Ask"},
		},
		Name:    "Software Lead",
		Role:    "software-lead",
		Model:   "test-model",
		Sandbox: config.Sandbox,
	}, config)

	session.InstallTools()
	tool := session.GetTool("humans")

	humans_tool, ok := tool.(*humans.Humans)

	if ok == false {
		t.Fatalf("Expected humans tool")
	}

	return session, humans_tool

}

func TestQuestionsRouteListsAndAnswers(t *testing.T) {

	session, _ := newQuestionsRouteSession(t)
	done := make(chan struct{})

	go func() {

		_ = session.CallTool("call_1", "humans", "Ask", map[string]any{"question": "What is your name?"})
		close(done)

	}()

	deadline := time.Now().Add(2 * time.Second)
	questions := make([]*types.Question, 0)

	for time.Now().Before(deadline) == true {

		request := httptest.NewRequest(http.MethodGet, "/api/session/questions", nil)
		response := httptest.NewRecorder()
		Questions(session, request, response)

		if response.Code != http.StatusOK {
			t.Fatalf("Expected status %d, got %d", http.StatusOK, response.Code)
		}

		questions = make([]*types.Question, 0)
		err := json.Unmarshal(response.Body.Bytes(), &questions)

		if err != nil {
			t.Fatalf("Expected valid question JSON, got %v", err)
		}

		if len(questions) > 0 {
			break
		}

		time.Sleep(10 * time.Millisecond)

	}

	if len(questions) == 0 || questions[0].ID == "" {
		t.Fatalf("Expected a pending question with an ID")
	}

	payload := strings.NewReader(`{"id":"` + questions[0].ID + `","answer":"Alice"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/session/answer", payload)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	Answer(session, request, response)

	if response.Code != http.StatusOK {
		t.Fatalf("Expected answer status %d, got %d: %s", http.StatusOK, response.Code, response.Body.String())
	}

	select {

	case <-done:

	case <-time.After(2 * time.Second):
		t.Fatalf("Expected the Ask call to return")

	}

}
