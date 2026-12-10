package engine

import "exocomp/schemas"
import "exocomp/tools/humans"
import "testing"
import "time"

func TestSession_AnswerQuestionAppendsSingleToolResult(t *testing.T) {

	session := newTestSession()
	tool := humans.NewHumans([]string{"Ask"}, ".", ".")
	session.SetTool(tool)

	session.Agent.Messages = append(session.Agent.Messages, &schemas.Message{
		Role: "assistant",
		ToolCalls: []schemas.ToolCall{{
			ID:   "call_1",
			Type: "function",
			Function: schemas.ToolCallFunction{
				Name:         "humans.Ask",
				ArgumentsRaw: []byte(`{"question":"What is your name?"}`),
			},
		}},
	})

	done := make(chan struct{})

	go func() {

		_ = session.CallTool("call_1", "humans", "Ask", map[string]any{"question": "What is your name?"})
		close(done)

	}()

	deadline := time.Now().Add(2 * time.Second)
	question_id := ""

	for time.Now().Before(deadline) == true {

		questions := session.GetQuestions()

		if len(questions) > 0 {

			question_id = questions[0].ID
			break

		}

		time.Sleep(10 * time.Millisecond)

	}

	if question_id == "" {
		t.Fatalf("Expected a pending question")
	}

	if err := session.AnswerQuestion(question_id, "Alice"); err != nil {
		t.Fatalf("Expected answer to succeed, got %s", err)
	}

	select {

	case <-done:

	case <-time.After(2 * time.Second):
		t.Fatalf("Expected the Ask call to return")

	}

	count := 0

	for _, message := range session.Agent.Messages {
		if message.Role == "tool" && message.ToolCallID == "call_1" {
			count++
		}
	}

	if count != 1 {
		t.Errorf("Expected exactly one tool result for call_1, got %d", count)
	}

}
