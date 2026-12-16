package engine

import "exocomp/schemas"
import "exocomp/types"
import "encoding/json"
import "errors"
import "net/http"
import net_url "net/url"
import "os"
import "path/filepath"
import "strings"
import "testing"

const testValidSummary = `## Objective
- Complete the current task.

## Requirements
- Keep existing behavior.

## Decisions
- Use checkpoints.

## Work State
### Completed
- Added compaction state.
### Active
- Testing compaction.
### Blocked
- (none)

## Next Move
1. Finish tests.

## Relevant Files
- ` + "`source/engine/Session.go`" + `: request loop.

## Important Context
- (none)`

func compactionChatResponse(content string) string {

	payload := map[string]any{
		"choices": []map[string]any{{
			"message": map[string]any{
				"role":    "assistant",
				"content": content,
			},
		}},
	}

	encoded, _ := json.Marshal(payload)
	return string(encoded)

}

func TestSession_CompactIfNeededCompactsOlderHistory(t *testing.T) {

	old_content := strings.Repeat("oldwork ", 400)

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{status: http.StatusOK, body: compactionChatResponse(testValidSummary)},
			{status: http.StatusOK, body: compactionChatResponse("done")},
		},
	}

	session := newRetryTestSession(transport)
	session.Config.Compaction = types.CompactionConfig{
		Auto:   true,
		Keep:   types.Tokens(1),
		Buffer: "15%",
	}
	session.Agent.ContextUsage.Length = 1000
	session.Agent.Messages = []*schemas.Message{
		{Role: "system", Content: "system prompt"},
		{Role: "user", Content: old_content},
		{Role: "assistant", Content: old_content},
		{Role: "user", Content: "latest request"},
	}

	err0 := session.inferChatCompletions()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	if transport.calls != 2 {
		t.Fatalf("Expected summary and request calls, got %d", transport.calls)
	}

	if session.Agent.Compaction == nil {
		t.Fatalf("Expected a compaction checkpoint")
	}

	if session.Agent.Compaction.SummarizedCount != 2 {
		t.Errorf("Expected 2 summarized messages, got %d", session.Agent.Compaction.SummarizedCount)
	}

	if len(session.Agent.Messages) != 5 {
		t.Errorf("Expected stored transcript plus response to remain intact, got %d messages", len(session.Agent.Messages))
	}

	if strings.Contains(transport.bodies[1], "conversation-checkpoint") == false {
		t.Errorf("Expected checkpoint in active request")
	}

	if strings.Contains(transport.bodies[1], "latest request") == false {
		t.Errorf("Expected recent tail in active request")
	}

	if strings.Contains(transport.bodies[1], old_content) == true {
		t.Errorf("Expected summarized history to be removed from active request")
	}

	if session.GetLastMessage().Content != "done" {
		t.Errorf("Expected final assistant response")
	}

}

func TestSession_CompactIfNeededUsesPreviousSummaryIncrementally(t *testing.T) {

	old_content := strings.Repeat("OLD_MARKER ", 300)
	new_content := strings.Repeat("NEW_MARKER ", 300)

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{status: http.StatusOK, body: compactionChatResponse(testValidSummary)},
			{status: http.StatusOK, body: compactionChatResponse("done")},
		},
	}

	session := newRetryTestSession(transport)
	session.Config.Compaction = types.CompactionConfig{
		Auto:   true,
		Keep:   types.Tokens(1),
		Buffer: "15%",
	}
	session.Agent.ContextUsage.Length = 1000
	session.Agent.Messages = []*schemas.Message{
		{Role: "system", Content: "system"},
		{Role: "user", Content: old_content},
		{Role: "user", Content: new_content},
		{Role: "assistant", Content: new_content},
		{Role: "user", Content: "latest"},
	}
	session.Agent.Compaction = &types.CompactionState{
		Summary:         "previous checkpoint summary",
		SummarizedCount: 1,
		Compactions:     1,
	}

	err0 := session.inferChatCompletions()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	if transport.calls != 2 {
		t.Fatalf("Expected summary and request calls, got %d", transport.calls)
	}

	summary_prompt := transport.bodies[0]

	if strings.Contains(summary_prompt, "previous checkpoint summary") == false {
		t.Errorf("Expected previous summary in summary request")
	}

	if strings.Contains(summary_prompt, "NEW_MARKER") == false {
		t.Errorf("Expected new messages in summary request")
	}

	if strings.Contains(summary_prompt, "OLD_MARKER") == true {
		t.Errorf("Expected already summarized messages not to be resummarized")
	}

	if session.Agent.Compaction.SummarizedCount != 3 {
		t.Errorf("Expected 3 summarized messages, got %d", session.Agent.Compaction.SummarizedCount)
	}

}

func TestSession_InferChatCompletionsRecoversOnceFromOverflow(t *testing.T) {

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{
				status: http.StatusBadRequest,
				body:   `{"error":{"code":"context_length_exceeded","message":"maximum context length exceeded"}}`,
			},
			{status: http.StatusOK, body: compactionChatResponse(testValidSummary)},
			{status: http.StatusOK, body: compactionChatResponse("done")},
		},
	}

	session := newRetryTestSession(transport)
	session.Config.Compaction = types.CompactionConfig{
		Auto:   true,
		Keep:   types.Tokens(15000),
		Buffer: "15%",
	}
	session.Agent.ContextUsage.Length = 100000
	session.Agent.Messages = []*schemas.Message{
		{Role: "user", Content: "hello"},
	}

	err0 := session.inferChatCompletions()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	if transport.calls != 3 {
		t.Fatalf("Expected overflow, summary and retry calls, got %d", transport.calls)
	}

	if session.Agent.Compaction == nil || session.Agent.Compaction.Compactions != 1 {
		t.Fatalf("Expected one compaction checkpoint")
	}

	user_messages := 0

	for _, message := range session.Agent.Messages {
		if message.Role == "user" {
			user_messages++
		}
	}

	if user_messages != 1 {
		t.Errorf("Expected the pending user message not to be duplicated, got %d", user_messages)
	}

	if strings.Contains(transport.bodies[2], "conversation-checkpoint") == false {
		t.Errorf("Expected retry request to use checkpoint")
	}

	if session.GetLastMessage().Content != "done" {
		t.Errorf("Expected final assistant response")
	}

}

func TestSession_InferChatCompletionsStopsAfterSecondOverflow(t *testing.T) {

	overflow := retryMockResponse{
		status: http.StatusBadRequest,
		body:   `{"error":{"code":"context_length_exceeded","message":"maximum context length exceeded"}}`,
	}

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			overflow,
			{status: http.StatusOK, body: compactionChatResponse(testValidSummary)},
			overflow,
		},
	}

	session := newRetryTestSession(transport)
	session.Config.Compaction = types.CompactionConfig{
		Auto:   true,
		Keep:   types.Tokens(15000),
		Buffer: "15%",
	}
	session.Agent.ContextUsage.Length = 100000
	session.Agent.Messages = []*schemas.Message{{Role: "user", Content: "hello"}}

	err0 := session.inferChatCompletions()

	if err0 == nil {
		t.Fatalf("Expected an error after second overflow")
	}

	if transport.calls != 3 {
		t.Errorf("Expected exactly one recovery attempt, got %d calls", transport.calls)
	}

}

func TestSession_InferChatCompletionsReportsCompactionFailureOnOverflow(t *testing.T) {

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{
				status: http.StatusBadRequest,
				body:   `{"error":{"code":"context_length_exceeded","message":"maximum context length exceeded"}}`,
			},
			{
				status: http.StatusBadRequest,
				body:   `{"error":{"message":"bad summary request"}}`,
			},
		},
	}

	session := newRetryTestSession(transport)
	session.Config.Compaction = types.CompactionConfig{
		Auto:   true,
		Keep:   types.Tokens(15000),
		Buffer: "15%",
	}
	session.Agent.ContextUsage.Length = 100000
	session.Agent.Messages = []*schemas.Message{{Role: "user", Content: "hello"}}

	err0 := session.inferChatCompletions()

	if err0 == nil || strings.Contains(err0.Error(), "compaction failed") == false {
		t.Fatalf("Expected compaction failure error, got %v", err0)
	}

	if session.Agent.Compaction != nil {
		t.Errorf("Expected state to remain unchanged on failure")
	}

}

func TestSession_CompactManualShortHistory(t *testing.T) {

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{status: http.StatusOK, body: compactionChatResponse(testValidSummary)},
		},
	}

	session := newRetryTestSession(transport)
	session.Agent.Messages = []*schemas.Message{
		{Role: "system", Content: "system"},
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: "hi"},
	}

	err0 := session.Compact()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	if transport.calls != 1 {
		t.Errorf("Expected one summary call, got %d", transport.calls)
	}

	if session.Agent.Compaction == nil || session.Agent.Compaction.SummarizedCount != 2 {
		t.Errorf("Expected all non-system messages summarized")
	}

	if len(session.Agent.Messages) != 3 {
		t.Errorf("Expected stored history to remain intact")
	}

	if len(session.GetActiveMessages()) != 2 {
		t.Errorf("Expected system and checkpoint active messages")
	}

}

func TestSession_CompactReturnsNothingToCompact(t *testing.T) {

	session := newTestSession()
	session.Agent.Messages = []*schemas.Message{{Role: "system", Content: "system"}}

	err0 := session.Compact()

	if errors.Is(err0, ErrorNothingToCompact) == false {
		t.Errorf("Expected ErrorNothingToCompact, got %v", err0)
	}

}

func TestSession_CompactRejectsBusySession(t *testing.T) {

	transport := &retryMockTransport{responses: []retryMockResponse{{status: http.StatusOK, body: compactionChatResponse(testValidSummary)}}}
	session := newRetryTestSession(transport)
	session.Waiting = true

	err0 := session.Compact()

	if err0 == nil || strings.Contains(err0.Error(), "busy") == false {
		t.Fatalf("Expected busy error, got %v", err0)
	}

	if transport.calls != 0 {
		t.Errorf("Expected no provider calls")
	}

}

func TestSession_CompactRetriesInvalidSummaryFormatOnce(t *testing.T) {

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{status: http.StatusOK, body: compactionChatResponse("not a structured summary")},
			{status: http.StatusOK, body: compactionChatResponse(testValidSummary)},
		},
	}

	session := newRetryTestSession(transport)
	session.Agent.Messages = []*schemas.Message{{Role: "user", Content: "hello"}}

	err0 := session.Compact()

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	if transport.calls != 2 {
		t.Errorf("Expected one validation retry, got %d calls", transport.calls)
	}

	if strings.Contains(transport.bodies[1], "did not fill in the required summary template") == false {
		t.Errorf("Expected correction prompt on retry")
	}

}

func TestSession_CompactRejectsPersistentlyInvalidSummary(t *testing.T) {

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{status: http.StatusOK, body: compactionChatResponse("invalid one")},
			{status: http.StatusOK, body: compactionChatResponse("invalid two")},
		},
	}

	session := newRetryTestSession(transport)
	session.Agent.Messages = []*schemas.Message{{Role: "user", Content: "hello"}}

	err0 := session.Compact()

	if err0 == nil {
		t.Fatalf("Expected validation error")
	}

	if session.Agent.Compaction != nil {
		t.Errorf("Expected no state change on invalid summary")
	}

}

func TestSession_SummaryForSwitchUsesSharedSummarizer(t *testing.T) {

	transport := &retryMockTransport{
		responses: []retryMockResponse{
			{status: http.StatusOK, body: compactionChatResponse(testValidSummary)},
		},
	}

	session := newRetryTestSession(transport)
	messages := []*schemas.Message{
		{Role: "system", Content: "system prompt"},
		{Role: "user", Content: "switch task"},
	}

	summary, err0 := session.summaryForSwitch(messages)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	if summary != testValidSummary {
		t.Errorf("Expected structured summary")
	}

	if strings.Contains(transport.bodies[0], "switch task") == false {
		t.Errorf("Expected conversation in summary request")
	}

	if strings.Contains(transport.bodies[0], "system prompt") == true {
		t.Errorf("Expected system prompt excluded from summary input")
	}

}

func TestSession_RecoveryPreservesCompactionState(t *testing.T) {

	playground := t.TempDir()
	url, _ := net_url.Parse("http://localhost:11434/v1")
	config := types.NewConfig("Lead", "software-lead", "test-model", "", 0.0, playground, playground, url, false)
	agent := &types.Agent{
		Name:  "Lead",
		Role:  "software-lead",
		Model: "test-model",
		Messages: []*schemas.Message{
			{Role: "system", Content: "system"},
			{Role: "user", Content: "old"},
			{Role: "user", Content: "recent"},
		},
		Compaction: &types.CompactionState{
			Summary:         "summary",
			SummarizedCount: 1,
			Compactions:     1,
		},
	}

	session := NewSession(agent, config)
	err0 := session.Recovery.BackupSession(session)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	data, err1 := os.ReadFile(filepath.Join(playground, ".exocomp", "session.json"))

	if err1 != nil {
		t.Fatalf("Expected backup file, got %v", err1)
	}

	if strings.Contains(string(data), "summarized-count") == false {
		t.Errorf("Expected compaction state in backup")
	}

	restored := session.Recovery.RestoreSession(config)

	if restored == nil || restored.Agent == nil || restored.Agent.Compaction == nil {
		t.Fatalf("Expected restored compaction state")
	}

	if restored.Agent.Compaction.Summary != "summary" || restored.Agent.Compaction.SummarizedCount != 1 {
		t.Errorf("Expected compaction state to round-trip")
	}

}

func TestSession_GetActiveMessagesClampsRestoredCount(t *testing.T) {

	session := newTestSession()
	session.Agent.Messages = []*schemas.Message{
		{Role: "system", Content: "system"},
		{Role: "user", Content: "recent"},
	}
	session.Agent.Compaction = &types.CompactionState{
		Summary:         "summary",
		SummarizedCount: 99,
	}

	active := session.GetActiveMessages()

	if len(active) != 2 {
		t.Errorf("Expected system and checkpoint only, got %d", len(active))
	}

}
