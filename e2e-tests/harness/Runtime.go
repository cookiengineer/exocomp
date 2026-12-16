package harness

import "exocomp/engine"
import "exocomp/schemas"
import "exocomp/tools/agents"
import "exocomp/tools/requirements"
import "exocomp/types"
import "encoding/json"
import "fmt"
import "os"
import "path/filepath"
import "strings"
import "sync"
import "testing"
import "time"

type Runtime struct {
	Scenario    *Scenario
	Session     *engine.Session
	Mock        *MockLLM
	Workspace   string
	ScenarioDir string
}

func (runtime *Runtime) Run(t *testing.T, timeout time.Duration) error {

	t.Helper()

	human_errors := make([]string, 0)
	human_errors_mutex := &sync.Mutex{}
	stop := make(chan struct{})
	human_done := make(chan struct{})

	go func() {

		runtime.answerQuestions(stop, human_errors_mutex, &human_errors)
		close(human_done)

	}()

	done := make(chan error, 1)

	go func() {
		done <- runtime.Session.SendChatRequest(schemas.Message{
			Role:    "user",
			Content: runtime.Scenario.Lead.User,
		})
	}()

	var run_error error

	select {

	case run_error = <-done:

	case <-time.After(timeout):

		run_error = fmt.Errorf("harness.Run: Scenario timed out after %s", timeout)
		runtime.fireAllAgents()

	}

	close(stop)
	<-human_done

	if len(human_errors) > 0 {
		return fmt.Errorf("harness.Run: Human harness errors: %s", strings.Join(human_errors, "; "))
	} else if errors := runtime.Mock.Errors(); len(errors) > 0 {
		return fmt.Errorf("harness.Run: Mock server errors: %s", strings.Join(errors, "; "))
	} else {
		return run_error
	}

}

func (runtime *Runtime) answerQuestions(stop chan struct{}, mutex *sync.Mutex, errors *[]string) {

	seen := make(map[string]bool)

	for {

		select {

		case <-stop:
			return

		default:

		}

		questions := runtime.Session.GetQuestions()

		for _, question := range questions {

			if question != nil && seen[question.ID] == false {
				runtime.answerQuestion(question, mutex, errors, seen)
			}

		}

		time.Sleep(10 * time.Millisecond)

	}

}

func (runtime *Runtime) answerQuestion(question *types.Question, mutex *sync.Mutex, errors *[]string, seen map[string]bool) {

	rule := runtime.matchHumanRule(question.Question)

	if rule != nil {

		answer, err0 := runtime.humanAnswer(rule, question)

		if err0 == nil {

			if err1 := runtime.Session.AnswerQuestion(question.ID, answer); err1 == nil {
				seen[question.ID] = true
			} else {

				mutex.Lock()
				*errors = append(*errors, fmt.Sprintf("cannot answer %q: %s", question.Question, err1.Error()))
				mutex.Unlock()

			}

		} else {

			mutex.Lock()
			*errors = append(*errors, err0.Error())
			mutex.Unlock()
			seen[question.ID] = true

		}

	} else {

		mutex.Lock()
		*errors = append(*errors, fmt.Sprintf("no human rule for %q", question.Question))
		mutex.Unlock()
		seen[question.ID] = true

	}

}

func (runtime *Runtime) matchHumanRule(question string) *HumanRule {

	for index := range runtime.Scenario.Humans {

		rule := &runtime.Scenario.Humans[index]

		if rule.Match == "" || strings.Contains(question, rule.Match) == true {
			return rule
		}

	}

	return nil

}

func (runtime *Runtime) humanAnswer(rule *HumanRule, question *types.Question) (string, error) {

	if question.Type == "Permission" {

		capabilities := rule.Grant

		if rule.GrantAll == true {
			capabilities = question.Capabilities
		}

		encoded, err := json.Marshal(capabilities)

		if err == nil {
			return string(encoded), nil
		} else {
			return "", fmt.Errorf("harness.Run: Cannot encode permission answer.")
		}

	} else if rule.Answer != "" {
		return rule.Answer, nil
	} else if question.Type == "Choose" && len(question.Options) > 0 {
		return question.Options[0], nil
	} else {
		return "", fmt.Errorf("harness.Run: Empty human answer for %q", question.Question)
	}

}

func (runtime *Runtime) fireAllAgents() {

	tool := runtime.Session.GetTool("agents")

	if tool != nil {

		agents_tool, ok := tool.(*agents.Agents)

		if ok == true {

			for _, name := range agents_tool.GetNames() {
				_, _ = agents_tool.Fire(name)
			}

		}

	}

}

// Stop terminates any remaining contractor processes. Tests register this
// before the session/mock cleanup runs.
func (runtime *Runtime) Stop() {
	runtime.fireAllAgents()
}

func (runtime *Runtime) Assert(t *testing.T) {

	t.Helper()

	if runtime.Scenario.Assert.LeadRole != "" && runtime.Session.Agent.Role != runtime.Scenario.Assert.LeadRole {
		t.Errorf("expected lead role %q, got %q", runtime.Scenario.Assert.LeadRole, runtime.Session.Agent.Role)
	}

	if runtime.Scenario.Assert.LeadContains != "" {
		runtime.assertLeadContains(t)
	}

	if runtime.Scenario.Assert.LeadCompactionContains != "" {

		summary := ""

		if runtime.Session.Agent != nil && runtime.Session.Agent.Compaction != nil {
			summary = runtime.Session.Agent.Compaction.Summary
		}

		if strings.Contains(summary, runtime.Scenario.Assert.LeadCompactionContains) == false {
			t.Errorf("expected lead compaction summary to contain %q", runtime.Scenario.Assert.LeadCompactionContains)
		}

	}

	for _, expected := range runtime.Scenario.Assert.LeadTraceContains {
		runtime.assertLeadTraceContains(t, expected)
	}

	runtime.assertToolIntegrity(t, runtime.Session.Agent.Messages)

	for _, agent := range runtime.Session.GetAgents() {

		if agent != runtime.Session.Agent {
			runtime.assertToolIntegrity(t, agent.Messages)
		}

	}

	for _, expected := range runtime.Scenario.Assert.Requirements {
		runtime.assertRequirement(t, expected)
	}

	if len(runtime.Scenario.Assert.Findings) > 0 {
		runtime.assertFindings(t)
	}

	for _, expected := range runtime.Scenario.Assert.AgentStatus {
		runtime.assertAgentStatus(t, expected)
	}

	for role, expected := range runtime.Scenario.Assert.TraceContains {
		runtime.assertTraceContains(t, role, expected)
	}

	for _, expected := range runtime.Scenario.Assert.Files {
		runtime.assertFile(t, expected)
	}

	for role, expected := range runtime.Scenario.Assert.MockUser {
		runtime.assertMockUser(t, role, expected)
	}

	for role, expected := range runtime.Scenario.Assert.MockTools {
		runtime.assertMockTools(t, role, expected)
	}

}

func (runtime *Runtime) assertLeadContains(t *testing.T) {

	t.Helper()

	found := false

	for _, message := range runtime.Session.Agent.Messages {

		if message != nil && strings.Contains(message.Content, runtime.Scenario.Assert.LeadContains) == true {

			found = true
			break

		}

	}

	if found == false {
		t.Errorf("expected lead transcript to contain %q", runtime.Scenario.Assert.LeadContains)
	}

}

func (runtime *Runtime) assertLeadTraceContains(t *testing.T, expected string) {

	t.Helper()

	found := false

	for _, message := range runtime.Session.Agent.Messages {

		if message != nil && strings.Contains(message.Content, expected) == true {

			found = true
			break

		}

	}

	if found == false {
		t.Errorf("expected lead transcript to contain %q", expected)
	}

}

func (runtime *Runtime) assertRequirement(t *testing.T, expected RequirementAssert) {

	t.Helper()

	tool := runtime.Session.GetTool("requirements")

	if tool == nil {
		t.Errorf("requirements tool is not installed")
	} else if requirements_tool, ok := tool.(*requirements.Requirements); ok == false {
		t.Errorf("requirements tool has unexpected type")
	} else if result, err := requirements_tool.List(); err != nil {
		t.Errorf("requirements.List failed: %s", err)
	} else {

		if strings.Contains(result, "Symbol: \""+expected.Symbol+"\"") == false {
			t.Errorf("expected requirement %q to exist, got: %s", expected.Symbol, result)
		}

		if expected.File != "" && strings.Contains(result, expected.File) == false {
			t.Errorf("expected requirement file %q in: %s", expected.File, result)
		}

	}

}

func (runtime *Runtime) assertFindings(t *testing.T) {

	t.Helper()

	tool := runtime.Session.GetTool("findings")

	if tool == nil {
		t.Errorf("findings tool is not installed")
	} else if result, err := tool.Call("List", map[string]any{}); err != nil {
		t.Errorf("findings.List failed: %s", err)
	} else {

		for _, expected := range runtime.Scenario.Assert.Findings {
			if strings.Contains(result, expected) == false {
				t.Errorf("expected findings to contain %q, got: %s", expected, result)
			}
		}

	}

}

func (runtime *Runtime) assertAgentStatus(t *testing.T, expected AgentStatusAssert) {

	t.Helper()

	found := false

	for _, agent := range runtime.Session.GetAgents() {

		if agent.Role == expected.Role {

			found = true

			if agent.Status != expected.Status {
				t.Errorf("expected agent role %q status %q, got %q", expected.Role, expected.Status, agent.Status)
			}

		}

	}

	if found == false {
		t.Errorf("expected an agent with role %q", expected.Role)
	}

}

func (runtime *Runtime) assertTraceContains(t *testing.T, role string, expected []string) {

	t.Helper()

	name := ""

	for _, agent := range runtime.Session.GetAgents() {

		if agent.Role == role {

			name = agent.Name
			break

		}

	}

	if name != "" {

		tool := runtime.Session.GetTool("agents")

		if tool == nil {
			t.Errorf("agents tool is not installed")
		} else if agents_tool, ok := tool.(*agents.Agents); ok == false {
			t.Errorf("agents tool has unexpected type")
		} else if trace, err := agents_tool.Trace(name, 100); err != nil {
			t.Errorf("agents.Trace failed: %s", err)
		} else {

			for _, fragment := range expected {
				if strings.Contains(trace, fragment) == false {
					t.Errorf("expected trace for %q to contain %q, got: %s", role, fragment, trace)
				}
			}

		}

	} else {
		t.Errorf("expected an agent with role %q for trace", role)
	}

}

func (runtime *Runtime) assertFile(t *testing.T, expected FileAssert) {

	t.Helper()

	path := strings.ReplaceAll(expected.Path, "{{workspace}}", runtime.Workspace)
	path = strings.ReplaceAll(path, "{{scenario_dir}}", runtime.ScenarioDir)

	if filepath.IsAbs(path) == false {
		path = filepath.Join(runtime.Workspace, path)
	}

	data, err := os.ReadFile(path)

	if expected.Exists != nil && *expected.Exists == false {

		if err == nil {
			t.Errorf("expected file %q not to exist", path)
		}

	} else if err != nil {
		t.Errorf("expected file %q to exist: %s", path, err)
	} else if expected.Contains != "" && strings.Contains(string(data), expected.Contains) == false {
		t.Errorf("expected file %q to contain %q, got: %s", path, expected.Contains, string(data))
	}

}

func (runtime *Runtime) assertMockUser(t *testing.T, role string, expected []string) {

	t.Helper()

	requests := runtime.Mock.RequestsForRole(role)

	for _, expected_message := range expected {

		found := false

		for _, request := range requests {

			for _, message := range request.Request.Messages {

				if message != nil && message.Role == "user" && strings.Contains(message.Content, expected_message) == true {

					found = true
					break

				}

			}

			if found == true {
				break
			}

		}

		if found == false {
			t.Errorf("expected role %q requests to contain user message %q", role, expected_message)
		}

	}

}

func (runtime *Runtime) assertMockTools(t *testing.T, role string, expected []string) {

	t.Helper()

	requests := runtime.Mock.RequestsForRole(role)

	if len(requests) == 0 {

		t.Errorf("expected at least one mock request for role %q", role)

	} else {

		for _, expected_tool := range expected {

			found := false

			for _, request := range requests {

				for _, tool := range request.Request.Tools {

					if tool.Function.Name == expected_tool {

						found = true
						break

					}

				}

				if found == true {
					break
				}

			}

			if found == false {
				t.Errorf("expected role %q request schemas to contain %q", role, expected_tool)
			}

		}

	}

}

func (runtime *Runtime) assertToolIntegrity(t *testing.T, messages []*schemas.Message) {

	t.Helper()

	known := make(map[string]bool)
	result_count := make(map[string]int)

	for _, message := range messages {

		if message == nil {
			continue
		}

		if message.Role == "assistant" {

			for _, call := range message.ToolCalls {

				if call.ID != "" {
					known[call.ID] = true
				}

			}

		} else if message.Role == "tool" {

			if message.ToolCallID == "" {
				t.Errorf("found tool result without tool_call_id: %q", message.Content)
			} else if known[message.ToolCallID] == false {
				t.Errorf("found orphan tool result for id %q: %q", message.ToolCallID, message.Content)
			} else {

				result_count[message.ToolCallID]++

				if result_count[message.ToolCallID] > 1 {
					t.Errorf("found duplicate tool result for id %q", message.ToolCallID)
				}

			}

		}

	}

}
