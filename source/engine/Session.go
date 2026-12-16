package engine

import "exocomp/adapters"
import "exocomp/agents"
import "exocomp/blueprints"
import "exocomp/schemas"
import "exocomp/tools"
import tools_agents "exocomp/tools/agents"
import tools_humans "exocomp/tools/humans"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_compaction "exocomp/utils/compaction"
import utils_tokens "exocomp/utils/tokens"
import "encoding/json"
import "errors"
import "fmt"
import "io"
import net_http "net/http"
import "os"
import "path/filepath"
import "sort"
import "strings"
import "sync"

type Session struct {
	Agent        *types.Agent             `json:"agent"`
	Config       *types.Config            `json:"config"`
	Console      *types.Console           `json:"console"`
	Blueprints   *blueprints.Store        `json:"-"`
	Capabilities *utils_capabilities.Set  `json:"-"`
	Recovery     *Recovery                `json:"-"`
	Waiting      bool                     `json:"waiting"`
	client       *net_http.Client         `json:"-"`
	mutex        *sync.RWMutex            `json:"-"`
	adapters     map[string]types.Adapter `json:"-"`
	tools        map[string]types.Tool    `json:"-"`
	changes      chan struct{}            `json:"-"`
	onSwitch     func(string) (string, error)
}

func NewSession(agent *types.Agent, config *types.Config) *Session {

	client := &net_http.Client{
		Timeout: utils_chat.RetryRequestTimeout,
	}

	store, _ := blueprints.NewStore(config.Playground)

	session := &Session{
		Agent:        agent,
		Config:       config,
		Console:      types.NewConsole(nil, nil, 0),
		Blueprints:   store,
		Capabilities: utils_capabilities.NewSet(),
		Recovery:     NewRecovery(config.Playground),
		Waiting:      false,
		client:       client,
		mutex:        &sync.RWMutex{},
		adapters:     make(map[string]types.Adapter),
		tools:        make(map[string]types.Tool),
		changes:      make(chan struct{}, 1),
	}

	session.mutex.Lock()

	if config != nil {

		if config.GetPrompt() != "" {

			session.Agent.Messages = append(session.Agent.Messages, &schemas.Message{
				Role:    "user",
				Content: config.GetPrompt(),
				Created: schemas.NewDatetime(),
			})

		}

	}

	session.Agent.ContextUsage.Length = session.Config.ResolveContextLength(session.Agent.Model)

	session.mutex.Unlock()

	return session

}

// NewSessionWithRecovery creates a fresh Session or restores the last session
// backup from the configured playground.
func NewSessionWithRecovery(agent *types.Agent, config *types.Config) (*Session, bool) {

	var session *Session = nil

	recovery := NewRecovery(config.Playground)

	if recovery.HasBackup() == true {

		session = recovery.RestoreSession(config)

		if session != nil {

			session.Console.Info("Restored Session from Backup")
			return session, true

		}

		session = NewSession(agent, config)
		session.Console.Warn("Could not restore Session from Backup")

	} else {
		session = NewSession(agent, config)
	}

	return session, false

}

func ParseSession(data []byte) (*Session, error) {

	if len(data) > 2 && data[0] == '{' && data[len(data)-1] == '}' {

		session := Session{}
		err := json.Unmarshal(data, &session)

		if err == nil {
			return &session, nil
		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("Session.ParseSession: Unsupported data format.")
	}

}

// Backup persists the session and its hired agents to the recovery folder.
func (session *Session) Backup() {

	if session != nil && session.Recovery != nil {
		session.Recovery.BackupSession(session)
	}

}

// BindAgents binds the agent switch hook to the agents tool. The hook is
// retained so it can be rebound after SwitchRole replaces the tool set.
func (session *Session) BindAgents(on_switch func(role string) (string, error)) {

	if session != nil && on_switch != nil {

		session.onSwitch = on_switch
		session.rebindAgentsTool()

	}

}

func (session *Session) Changes() <-chan struct{} {
	return session.changes
}

// InstallAdapters installs the provider adapters for the current agent model.
func (session *Session) InstallAdapters() {

	if session != nil && session.Agent != nil && session.Config != nil {
		session.SetAdapters(session.resolveAdapters())
	}

}

// resolveAdapters derives the active adapters from the current provider URL
// and resolved model so model or provider changes never keep stale transforms.
func (session *Session) resolveAdapters() []types.Adapter {

	result := make([]types.Adapter, 0)

	if session != nil && session.Agent != nil && session.Config != nil {

		can_resolve_url := session.Config.URL != nil

		if provider, ok := session.Config.Providers[session.Agent.Model]; ok == true && provider.URL != nil {
			can_resolve_url = true
		}

		if can_resolve_url == true {

			result = adapters.Adapterset(
				session.Config.ResolveURL(session.Agent.Model, ""),
				session.Config.ResolveModel(session.Agent.Model),
			)

		} else {
			result = adapters.Adapterset(
				nil,
				session.Config.ResolveModel(session.Agent.Model),
			)
		}

		sort.Slice(result, func(a int, b int) bool {
			return result[a].Name() < result[b].Name()
		})

	}

	return result

}

// normalizeMessage converts provider-shaped tool names in a message into the
// canonical internal namespace.Method schema before it enters chat history.
func (session *Session) normalizeMessage(message *schemas.Message) *schemas.Message {

	if message == nil {
		return nil
	} else {

		clone := message.Clone()

		if clone.ToolName != "" || len(clone.ToolCalls) > 0 {

			response := schemas.ChatResponse{
				Choices: []schemas.Choice{{
					Message: *clone,
				}},
			}

			for _, adapter := range session.resolveAdapters() {
				response = adapter.TransformResponse(response)
			}

			if len(response.Choices) > 0 {

				clone.ToolName = response.Choices[0].Message.ToolName
				clone.ToolCalls = response.Choices[0].Message.ToolCalls

			}

		}

		return clone

	}

}

// InstallAgents adds restored agents to the agents tool.
func (session *Session) InstallAgents(agents []*types.Agent) {

	if session != nil && len(agents) > 0 {

		tool := session.GetTool("agents.List")

		if tool != nil {

			agents_tool, ok := tool.(*tools_agents.Agents)

			if ok == true {

				for _, agent := range agents {

					if agent != nil {

						if session.Agent != nil && agent.Name == session.Agent.Name {
							continue
						}

						if agent.Status == "working" {

							agent.Status = "failed"
							agent.FinishedAt = schemas.NewDatetime()

						}

						agents_tool.SetAgent(agent)

					}

				}

			}

		}

	}

}

// InstallTools installs the tool set allowed by the current agent.
func (session *Session) InstallTools() {

	if session != nil && session.Agent != nil && session.Config != nil {

		toolset := make([]types.Tool, 0)

		if session.Capabilities == nil {
			session.Capabilities = utils_capabilities.NewSet()
		}

		if session.Agent.HasTools() == true {

			if session.Blueprints == nil {

				store, _ := blueprints.NewStore(session.Config.Playground)
				session.Blueprints = store

			}

			toolset = tools.Toolset(
				session.Blueprints,
				session.Config.Playground,
				session.Config.Sandbox,
				session.Config.Model,
				session.Config.URL,
				session.Config.Debug,
				session.Agent.Harness,
				session.Agent.Name,
				session.Capabilities,
			)

		}

		session.SetTools(toolset)

	}

}

func (session *Session) IsWaiting() bool {

	session.mutex.RLock()
	waiting := session.Waiting
	session.mutex.RUnlock()

	return waiting

}

func (session *Session) notifyChange() {

	if session.changes != nil {

		select {

		case session.changes <- struct{}{}:
		default:

		}

	}

}

func (session *Session) Destroy() {

	session.DestroyTools()

	if session.Capabilities != nil {
		session.Capabilities.Clear()
	}

	// NOTE: Only backup coordinator sessions, hired agents are backed up automatically
	if session.Recovery != nil && agents.IsCoordinatorRole(session.Agent.Role) == true {
		session.Recovery.BackupSession(session)
	}

}

// DestroyTools releases tools that own OS resources, such as interactive shell
// sessions, before the session or tool set is replaced.
func (session *Session) DestroyTools() {

	session.mutex.Lock()
	previous := session.tools
	session.tools = make(map[string]types.Tool)
	session.mutex.Unlock()

	session.destroyTools(previous)

}

func (session *Session) destroyTools(tools map[string]types.Tool) {

	for _, tool := range tools {

		if destroyable, ok := tool.(interface{ Destroy() }); ok == true {
			destroyable.Destroy()
		}

	}

}

func (session *Session) Init() error {

	defer session.notifyChange()

	// NOTE: First Message is System Prompt
	if len(session.Agent.Messages) > 0 {

		session.mutex.Lock()
		session.Waiting = true
		session.mutex.Unlock()

		err := session.inferChatCompletions()

		session.mutex.Lock()
		session.Waiting = false
		session.mutex.Unlock()

		session.notifyChange()

		return err

	} else {
		return fmt.Errorf("Session.Init: Session is empty, waiting for LLM system prompt.")
	}

}

func (session *Session) CallTool(id string, name string, method string, arguments map[string]any) error {

	defer session.notifyChange()

	raw_name := strings.TrimSpace(name)

	if index := strings.Index(raw_name, "."); index != -1 {

		if strings.TrimSpace(method) == "" {
			method = strings.TrimSpace(raw_name[index+1:])
		}

		raw_name = strings.TrimSpace(raw_name[0:index])

	}

	namespace := strings.ToLower(raw_name)
	tool := session.GetTool(namespace)

	if tool != nil {

		canonical, ok := utils_chat.CanonicalMethod(tool, method)

		if ok == true {
			method = canonical
		} else {
			tool = nil
		}

	}

	if tool != nil {

		result, err0 := tool.Call(method, arguments)

		if namespace == "skills" && method == "Load" {

			content := ""

			if err0 == nil {

				skill_name, ok1 := arguments["name"].(string)
				skill_content, err1 := tool.GetContent(skill_name)
				skill, ok2 := skill_content.(*types.Skill)

				if ok1 == true && err1 == nil && ok2 == true {

					err2 := session.LoadSkill(skill_name, skill)

					if err2 == nil {
						content = strings.TrimSpace(result)
					} else {
						content = fmt.Sprintf("Error: skills.Load: %s", err2.Error())
					}

				} else {
					content = fmt.Sprintf("Error: skills.Load: %s", "Attempt to escape policies")
				}

			} else {
				content = fmt.Sprintf("Error: skills.Load: %s", strings.TrimSpace(err0.Error()))
			}

			session.mutex.Lock()
			tmp := &schemas.Message{
				Role:       "tool",
				Content:    content,
				ToolCallID: id,
				ToolName:   namespace + "." + method,
				Created:    schemas.NewDatetime(),
			}
			session.Agent.Messages = append(session.Agent.Messages, tmp)
			session.mutex.Unlock()

			if strings.HasPrefix(content, "Error:") == true {
				return fmt.Errorf("%s", content)
			} else {
				return nil
			}

		} else if namespace == "skills" && method == "Unload" {

			content := ""

			if err0 == nil {

				skill_name, ok1 := arguments["name"].(string)
				skill_content, err1 := tool.GetContent(skill_name)
				skill, ok2 := skill_content.(*types.Skill)

				if ok1 == true && err1 == nil && ok2 == true {

					err2 := session.UnloadSkill(skill_name, skill)

					if err2 == nil {
						content = strings.TrimSpace(result)
					} else {
						content = fmt.Sprintf("Error: skills.Unload: %s", err2.Error())
					}

				} else {
					content = fmt.Sprintf("Error: skills.Unload: %s", "Attempt to escape policies")
				}

			} else {
				content = fmt.Sprintf("Error: skills.Unload: %s", strings.TrimSpace(err0.Error()))
			}

			session.mutex.Lock()
			tmp := &schemas.Message{
				Role:       "tool",
				Content:    content,
				ToolCallID: id,
				ToolName:   namespace + "." + method,
				Created:    schemas.NewDatetime(),
			}
			session.Agent.Messages = append(session.Agent.Messages, tmp)
			session.mutex.Unlock()

			if strings.HasPrefix(content, "Error:") == true {
				return fmt.Errorf("%s", content)
			} else {
				return nil
			}

		} else if namespace == "agents" && method == "Switch" && err0 == nil {

			// NOTE: A successful switch already installed the fresh system prompt and history summary.
			return nil

		} else {

			content := ""

			if err0 == nil {
				content = strings.TrimSpace(result)
			} else {
				content = fmt.Sprintf("Error: %s", strings.TrimSpace(err0.Error()))
			}

			session.mutex.Lock()
			tmp := &schemas.Message{
				Role:       "tool",
				Content:    content,
				ToolCallID: id,
				ToolName:   namespace + "." + method,
				Created:    schemas.NewDatetime(),
			}
			session.Agent.Messages = append(session.Agent.Messages, tmp)
			session.mutex.Unlock()

			if strings.HasPrefix(content, "Error:") == true {
				return fmt.Errorf("%s", content)
			} else {
				return nil
			}

		}

	} else {

		args_blob, _ := json.Marshal(arguments)
		json_blob, _ := json.Marshal(schemas.ToolCall{
			Type: "function",
			Function: schemas.ToolCallFunction{
				Name:         namespace + "." + method,
				ArgumentsRaw: args_blob,
			},
		})

		session.mutex.Lock()
		tmp := &schemas.Message{
			Role: "tool",
			Content: strings.Join([]string{
				fmt.Sprintf("Error: %s.%s: Tool does not exist or is not allowed.", namespace, method),
				"",
				string(json_blob),
			}, "\n"),
			ToolCallID: id,
			ToolName:   namespace + "." + method,
			Created:    schemas.NewDatetime(),
		}
		session.Agent.Messages = append(session.Agent.Messages, tmp)
		session.mutex.Unlock()

		return fmt.Errorf("Session.CallTool: %s.%s: Tool does not exist or is not allowed.", namespace, method)

	}

}

// GetQuestions returns the currently pending human questions of the main
// session. Contractor questions are proxied through agents.Wait and are not
// shown directly in the UI.
func (session *Session) GetQuestions() []*types.Question {

	result := make([]*types.Question, 0)

	tool := session.GetTool("humans")

	if tool != nil {

		if humans_tool, ok := tool.(*tools_humans.Humans); ok == true {
			result = append(result, humans_tool.Snapshot()...)
		}

	}

	return result

}

// AnswerQuestion resolves a pending human question by its stable ID. It does
// not append a tool message: the blocked humans.Ask/humans.Choose call owns the
// tool result and appends it when it resumes.
func (session *Session) AnswerQuestion(id string, answer string) error {

	tool := session.GetTool("humans")

	if tool != nil {

		if humans_tool, ok := tool.(*tools_humans.Humans); ok == true {

			_, err := humans_tool.AnswerByID(id, answer)

			if err == nil {
				return nil
			} else {
				return err
			}

		}

	}

	return fmt.Errorf("Session.AnswerQuestion: No humans tool available.")

}

func (session *Session) GetAdapter(search string) types.Adapter {

	name := strings.ToLower(search)

	session.mutex.RLock()
	adapter, ok := session.adapters[name]
	session.mutex.RUnlock()

	if ok == true {
		return adapter
	} else {
		return nil
	}

}

func (session *Session) GetAdapters() []types.Adapter {

	result := make([]types.Adapter, 0)

	session.mutex.RLock()

	for _, adapter := range session.adapters {
		result = append(result, adapter)
	}

	session.mutex.RUnlock()

	sort.Slice(result, func(a int, b int) bool {
		return result[a].Name() < result[b].Name()
	})

	return result

}

func (session *Session) GetConsoleMessages(from int) []types.ConsoleMessage {

	if session.Console != nil {
		return session.Console.GetMessages(from)
	} else {
		return []types.ConsoleMessage{}
	}

}

func (session *Session) GetLastMessage() *schemas.Message {

	session.mutex.RLock()
	defer session.mutex.RUnlock()

	if len(session.Agent.Messages) > 0 {
		return session.Agent.Messages[len(session.Agent.Messages)-1]
	} else {
		return nil
	}

}

func (session *Session) GetAgent(name string) *types.Agent {

	if session == nil {
		return nil
	} else {

		if session.Agent != nil {

			session.mutex.RLock()
			lead_name := session.Agent.Name
			agent := (*types.Agent)(nil)

			if name == "" || name == lead_name {
				agent = session.Agent.Clone()
			}

			session.mutex.RUnlock()

			if agent != nil {
				return agent
			}

		}

		tool := session.GetTool("agents.List")

		if tool != nil {

			agents_tool, ok := tool.(*tools_agents.Agents)

			if ok == true {
				return agents_tool.GetAgentSnapshot(name)
			}

		}

		return nil

	}
}

func (session *Session) GetAgentInfo(name string) *types.Agent {

	if session == nil {
		return nil
	} else {

		if session.Agent != nil {

			session.mutex.RLock()
			lead_name := session.Agent.Name
			agent := (*types.Agent)(nil)

			if name == "" || name == lead_name {
				agent = session.Agent.CloneInfo()
			}

			session.mutex.RUnlock()

			if agent != nil {
				return agent
			}

		}

		tool := session.GetTool("agents.List")

		if tool != nil {

			agents_tool, ok := tool.(*tools_agents.Agents)

			if ok == true {
				return agents_tool.GetAgentInfo(name)
			}

		}

		return nil

	}
}

func (session *Session) GetAgentMessages(name string) ([]*schemas.Message, bool) {

	if session != nil {

		if session.Agent != nil {

			session.mutex.RLock()
			lead_name := session.Agent.Name
			session.mutex.RUnlock()

			if name == "" || name == lead_name {
				return session.GetMessages(0), session.IsWaiting()
			}

		}

		tool := session.GetTool("agents.List")

		if tool != nil {

			agents_tool, ok := tool.(*tools_agents.Agents)

			if ok == true {

				agent := agents_tool.GetAgentSnapshot(name)

				if agent != nil {
					return agent.Messages, agent.Status == "working"
				}

			}

		}

		return []*schemas.Message{}, false

	} else {
		return []*schemas.Message{}, false
	}
}

func (session *Session) GetAgents() []*types.Agent {

	result := make([]*types.Agent, 0)

	if session == nil {
		return result
	} else {

		if session.Agent != nil {

			session.mutex.RLock()
			result = append(result, session.Agent.Clone())
			session.mutex.RUnlock()

		}

		tool := session.GetTool("agents.List")

		if tool != nil {

			agents_tool, ok := tool.(*tools_agents.Agents)

			if ok == true {

				seen := make(map[string]bool)

				if session.Agent != nil {
					seen[session.Agent.Name] = true
				}

				for _, agent := range agents_tool.GetAgents() {

					if agent != nil && seen[agent.Name] == false {

						seen[agent.Name] = true
						result = append(result, agent)

					}

				}

			}

		}

		return result

	}

}

func (session *Session) GetActiveMessages() []*schemas.Message {

	session.mutex.RLock()

	messages := session.Agent.Messages
	var state *types.CompactionState

	if session.Agent.Compaction != nil {

		tmp := *session.Agent.Compaction
		state = &tmp

	}

	result := utils_compaction.BuildActiveMessages(messages, state)

	session.mutex.RUnlock()

	return result

}

func (session *Session) GetMessages(from int) []*schemas.Message {

	session.mutex.RLock()
	defer session.mutex.RUnlock()

	result := make([]*schemas.Message, 0)

	if len(session.Agent.Messages) > 0 && from < len(session.Agent.Messages) {

		for m := from; m < len(session.Agent.Messages); m++ {
			result = append(result, session.Agent.Messages[m])
		}

	}

	return result

}

func (session *Session) GetTool(search string) types.Tool {

	session.mutex.RLock()
	defer session.mutex.RUnlock()

	if strings.Contains(search, ".") == true {

		tmp1 := strings.TrimSpace(search[0:strings.Index(search, ".")])
		tmp2 := strings.TrimSpace(search[strings.Index(search, ".")+1:])

		name := strings.ToLower(tmp1)
		tool, ok := session.tools[name]

		if ok == true {

			if _, found := utils_chat.CanonicalMethod(tool, tmp2); found == true {
				return tool
			}

		}

	} else {

		name := strings.ToLower(search)
		tool, ok := session.tools[name]

		if ok == true {
			return tool
		}

	}

	return nil

}

func (session *Session) GetTools() []types.Tool {

	session.mutex.RLock()
	defer session.mutex.RUnlock()

	result := make([]types.Tool, 0)

	for _, tool := range session.tools {
		result = append(result, tool)
	}

	return result

}

func (session *Session) GetToolSchemas() []schemas.Tool {

	session.mutex.RLock()
	defer session.mutex.RUnlock()

	result := make([]schemas.Tool, 0)

	for _, tool := range session.tools {

		for _, schema := range tool.Schemas() {
			result = append(result, schema)
		}

	}

	sort.Slice(result, func(a int, b int) bool {
		return result[a].Function.Name < result[b].Function.Name
	})

	return result

}

func (session *Session) LoadSkill(name string, skill *types.Skill) error {

	defer session.notifyChange()

	index := int(-1)
	missing_programs := make([]string, 0)
	missing_tools := make([]string, 0)

	session.mutex.Lock()

	for m, message := range session.Agent.Messages {

		if message.Role == "system" && message.Content == skill.Body {

			index = m
			break

		}

	}

	session.mutex.Unlock()

	if len(skill.AllowedPrograms) > 0 {

		for _, program_name := range skill.AllowedPrograms {

			found := false

			for _, program := range session.Agent.AllowedPrograms {

				if program == program_name {

					found = true
					break

				}

			}

			if found == false {
				missing_programs = append(missing_programs, program_name)
			}

		}

	}
	if len(skill.AllowedTools) > 0 {

		for _, tool_name := range skill.AllowedTools {

			found := false

			for _, tool := range session.Agent.AllowedTools {

				if tool == tool_name {

					found = true
					break

				}

			}

			if found == false {
				missing_tools = append(missing_tools, tool_name)
			}

		}

	}

	if index == -1 {

		if len(missing_tools) == 0 {

			system_messages := make([]*schemas.Message, 0)
			other_messages := make([]*schemas.Message, 0)

			session.mutex.Lock()

			for _, message := range session.Agent.Messages {

				if message.Role == "system" {
					system_messages = append(system_messages, message)
				} else {
					other_messages = append(other_messages, message)
				}

			}

			system_messages = append(system_messages, &schemas.Message{
				Role:    "system",
				Content: skill.Body,
				Created: schemas.NewDatetime(),
			})
			session.Agent.Messages = append(system_messages, other_messages...)

			session.mutex.Unlock()

			return nil

		} else {
			return fmt.Errorf("Session.LoadSkill: Can't load Skill because of missing Tools %s", strings.Join(missing_tools, " and "))
		}

	} else {
		return fmt.Errorf("Session.LoadSkill: %s", "Skill is already loaded.")
	}

}

func (session *Session) ReceiveChatResponse(response schemas.Message) error {

	defer session.notifyChange()

	if response.Role == "assistant" {

		session.mutex.Lock()
		tmp := response.Clone()
		tmp.Created = schemas.NewDatetime()
		session.Agent.Messages = append(session.Agent.Messages, tmp)
		session.mutex.Unlock()

		if len(response.ToolCalls) > 0 {

			for _, tool_call := range response.ToolCalls {

				tool_id, err0 := tool_call.GetID()
				tool_namespace, err1 := tool_call.GetNamespace()
				tool_method, err2 := tool_call.GetMethod()
				tool_arguments, err3 := tool_call.GetArguments()

				if err0 == nil && err1 == nil && err2 == nil && err3 == nil {

					// NOTE: agents.Wait blocks until the named agents finish or time out.
					// NOTE: humans.Ask blocks until the question is answered.
					session.CallTool(tool_id, tool_namespace, tool_method, tool_arguments)

				}

			}

			// NOTE: Remove earlier failed retries once an identical call succeeded.
			session.shrinkToolCalls()

			// NOTE: Only backup coordinator sessions, hired agents are backed up automatically
			if session.Recovery != nil && agents.IsCoordinatorRole(session.Agent.Role) == true {
				session.Recovery.BackupSession(session)
			}

			return session.inferChatCompletions()

		} else {

			// NOTE: Only backup coordinator sessions, hired agents are backed up automatically
			if session.Recovery != nil && agents.IsCoordinatorRole(session.Agent.Role) == true {
				session.Recovery.BackupSession(session)
			}

			return nil

		}

	} else {

		session.mutex.Lock()
		tmp := response.Clone()
		tmp.Created = schemas.NewDatetime()
		session.Agent.Messages = append(session.Agent.Messages, tmp)
		session.mutex.Unlock()

		return nil

	}

}

func (session *Session) SendAgentMessage(name string, content string) error {

	if session != nil {

		tool := session.GetTool("agents.List")

		if tool != nil {

			agents_tool, ok := tool.(*tools_agents.Agents)

			if ok == true {

				_, err := agents_tool.SendMessage(name, content)

				if err == nil {
					return nil
				} else {
					return err
				}

			} else {
				return fmt.Errorf("Session.SendAgentMessage: Agents tool does not exist.")
			}

		} else {
			return fmt.Errorf("Session.SendAgentMessage: Agents tool does not exist.")
		}

	} else {
		return fmt.Errorf("Session.SendAgentMessage: No session available.")
	}
}

func (session *Session) SendChatRequest(request schemas.Message) error {

	is_waiting := false

	session.mutex.RLock()
	is_waiting = session.Waiting
	session.mutex.RUnlock()

	if is_waiting == false {

		session.mutex.Lock()
		tmp := session.normalizeMessage(&request)
		tmp.Created = schemas.NewDatetime()
		session.Agent.Messages = append(session.Agent.Messages, tmp)
		session.Waiting = true

		session.mutex.Unlock()

		session.notifyChange()

		err := session.inferChatCompletions()

		session.mutex.Lock()
		session.Waiting = false
		session.mutex.Unlock()

		session.notifyChange()

		if err == nil {
			return nil
		} else {
			return err
		}

	} else {
		return fmt.Errorf("Session.SendChatRequest: Session is busy, waiting for LLM response.")
	}

}

func (session *Session) SetAdapter(adapter types.Adapter) {

	if adapter != nil {

		session.mutex.Lock()
		session.adapters[adapter.Name()] = adapter
		session.mutex.Unlock()

	}

}

func (session *Session) SetAdapters(adapters []types.Adapter) {

	session.mutex.Lock()
	session.adapters = make(map[string]types.Adapter)

	for _, adapter := range adapters {

		if adapter != nil {
			session.adapters[adapter.Name()] = adapter
		}

	}

	session.mutex.Unlock()

}

func (session *Session) SetTool(tool types.Tool) {

	session.mutex.Lock()
	defer session.mutex.Unlock()

	if tool != nil {
		session.tools[tool.Name()] = tool
	}

}

func (session *Session) SetTools(tools []types.Tool) {

	session.mutex.Lock()
	previous := session.tools
	session.tools = make(map[string]types.Tool)

	for _, tool := range tools {

		if tool != nil {
			session.tools[tool.Name()] = tool
		}

	}

	session.mutex.Unlock()

	session.destroyTools(previous)

}

func (session *Session) SwitchAgent(agent *types.Agent, summary string) error {

	defer session.notifyChange()

	if agent != nil {

		messages := make([]*schemas.Message, 0)

		for _, message := range agent.Messages {

			if message != nil && message.Role == "system" {
				messages = append(messages, message)
			}

		}

		trimmed_summary := strings.TrimSpace(summary)

		if trimmed_summary != "" {
			agent.Compaction = &types.CompactionState{
				Summary:         trimmed_summary,
				SummarizedCount: 0,
				Compactions:     1,
				UpdatedAt:       schemas.NewDatetime(),
			}
		} else {
			agent.Compaction = nil
		}

		session.mutex.Lock()

		agent.Messages = messages
		session.Agent = agent

		if session.Config != nil {

			session.Config.Update(
				agent.Name,
				agent.Role,
				agent.Model,
				session.Config.Prompt,
				agent.Temperature,
			)

			if agent.Harness != nil {
				session.Config.Harness = agent.Harness.Name
			}

			agent.ContextUsage.Length = session.Config.ResolveContextLength(agent.Model)

		}

		session.mutex.Unlock()

		if session.Capabilities != nil {
			session.Capabilities.Clear()
		}

		return nil

	} else {
		return fmt.Errorf("Session.SwitchAgent: Invalid agent.")
	}

}

// SwitchRole summarizes the current conversation, switches to the requested
// agent role and reinstalls the role-specific tools and adapters.
func (session *Session) SwitchRole(role string) (string, error) {

	if session != nil && session.Config != nil {

		tool := session.GetTool("agents.Switch")

		if tool != nil {

			messages := session.GetMessages(0)
			history := make([]*schemas.Message, 0)

			for m := 0; m < len(messages); m++ {

				message := messages[m]

				if message != nil && message.Role == "assistant" {

					tool_calls, err := utils_chat.FindToolCalls(message, []string{"agents.Switch"})

					if err == nil && len(tool_calls) > 0 {
						break
					}

				}

				history = append(history, message)

			}

			summary, err0 := session.summaryForSwitch(history)

			if err0 == nil {

				config := *session.Config

				config.Name = ""
				config.Role = role
				config.Harness = ""
				config.Model = ""
				config.Prompt = ""
				config.Temperature = 0.0
				config.Providers = make(map[string]types.Provider)

				for model, provider := range session.Config.Providers {
					config.Providers[model] = provider
				}

				if types.GlobalConfig != nil {

					for model, provider := range types.GlobalConfig.Providers {

						_, ok := config.Providers[model]

						if ok == false {
							config.Providers[model] = provider
						}

					}

				}

				new_agent := session.Blueprints.NewAgent(&config)

				if new_agent != nil {

					if session.Config.Providers == nil {
						session.Config.Providers = make(map[string]types.Provider)
					}

					for model, provider := range config.Providers {
						session.Config.Providers[model] = provider
					}

					err1 := session.SwitchAgent(new_agent, summary)

					if err1 == nil {

						session.InstallTools()
						session.InstallAdapters()
						session.rebindAgentsTool()

						return fmt.Sprintf("agents.Switch: Switched to agent role \"%s\".", new_agent.Role), nil

					} else {
						return "", fmt.Errorf("agents.Switch: %s", err1.Error())
					}

				} else {
					return "", fmt.Errorf("agents.Switch: Unknown agent role \"%s\".", role)
				}

			} else {
				return "", err0
			}

		} else {
			return "", fmt.Errorf("agents.Switch: Tool does not exist.")
		}

	} else {
		return "", fmt.Errorf("agents.Switch: No session available.")
	}

}

func (session *Session) UnloadSkill(name string, skill *types.Skill) error {

	defer session.notifyChange()

	index := int(-1)

	session.mutex.Lock()

	for m, message := range session.Agent.Messages {

		if message.Role == "system" && message.Content == skill.Body {

			index = m
			break

		}

	}

	session.mutex.Unlock()

	if index != -1 {

		system_messages := make([]*schemas.Message, 0)
		other_messages := make([]*schemas.Message, 0)

		session.mutex.Lock()

		for _, message := range session.Agent.Messages {

			if message.Role == "system" {

				if message.Content != skill.Body {
					system_messages = append(system_messages, message)
				}

			} else {
				other_messages = append(other_messages, message)
			}

		}

		session.Agent.Messages = append(system_messages, other_messages...)

		session.mutex.Unlock()

		return nil

	} else {
		return fmt.Errorf("Session.UnloadSkill: %s", "Skill is already unloaded.")
	}

}

// shrinkToolCalls removes failed tool calls from the agent context when a
// later call with the same tool name and arguments succeeded. Polling tools
// such as agents.Wait can produce many identical error results, and keeping
// them would unnecessarily consume the model context.
func (session *Session) shrinkToolCalls() {

	if session != nil && session.Agent != nil {

		session.mutex.Lock()

		old_messages := session.Agent.Messages
		shrunk, removed := utils_chat.ShrinkMessagesWithRemovals(old_messages)

		if len(removed) > 0 && session.Agent.Compaction != nil {

			removed_set := make(map[int]bool, len(removed))

			for _, index := range removed {
				removed_set[index] = true
			}

			non_system_index := 0
			removed_before := 0

			for index, message := range old_messages {

				if message != nil && message.Role != "system" {

					if removed_set[index] == true && non_system_index < session.Agent.Compaction.SummarizedCount {
						removed_before++
					}

					non_system_index++

				}

			}

			session.Agent.Compaction.SummarizedCount -= removed_before

			if session.Agent.Compaction.SummarizedCount < 0 {
				session.Agent.Compaction.SummarizedCount = 0
			}

		}

		session.Agent.Messages = shrunk
		session.mutex.Unlock()

	}

}

func (session *Session) compactionModel() string {

	if session != nil && session.Config != nil && session.Agent != nil {

		model := strings.TrimSpace(session.Config.Compaction.Model)

		if model != "" && session.Config.HasProvider(model) == true {
			return model
		} else {
			return session.Agent.Model
		}

	} else {
		return ""
	}

}

func (session *Session) compactionWindow(model string) int {

	if session != nil && session.Config != nil {

		if provider, ok := session.Config.Providers[model]; ok == true && provider.ContextLength > 0 {
			return int(provider.ContextLength)
		}

	}

	if session != nil && session.Agent != nil && session.Agent.ContextUsage.Length > 0 {
		return session.Agent.ContextUsage.Length
	} else {
		return 0
	}

}

func (session *Session) summarizeWithModel(system_prompt string, user_prompt string, model string) (string, int, []byte, error) {

	resolved_url := session.Config.ResolveURL(model, "/chat/completions")
	resolved_model := session.Config.ResolveModel(model)
	resolved_token := session.Config.ResolveToken(model)

	chat_request := schemas.ChatRequest{
		Model:       resolved_model,
		Temperature: 0.2,
		Messages: []*schemas.Message{
			{Role: "system", Content: system_prompt},
			{Role: "user", Content: user_prompt},
		},
		Stream:     false,
		Tools:      make([]schemas.Tool, 0),
		ToolChoice: "",
		Options:    nil,
	}

	chat_request = chat_request.Clone()

	adapter_list := adapters.Adapterset(resolved_url, resolved_model)

	for _, adapter := range adapter_list {
		chat_request = adapter.TransformRequest(chat_request)
	}

	request_payload, err0 := json.MarshalIndent(chat_request, "", "\t")

	if err0 == nil {

		response, err1 := utils_chat.ChatRequestWithRetry(
			session.client,
			request_payload,
			resolved_url.String(),
			resolved_token,
		)

		if err1 == nil {

			response_payload, err2 := io.ReadAll(response.Body)
			response.Body.Close()

			if err2 == nil {

				if response.StatusCode != 200 {
					return "", response.StatusCode, response_payload, fmt.Errorf("Session.Summarize: Summarizer returned HTTP %d.", response.StatusCode)
				}

				chat_response := schemas.ChatResponse{}
				err3 := json.Unmarshal(response_payload, &chat_response)

				if err3 == nil {

					chat_response = chat_response.Clone()

					for _, adapter := range adapter_list {
						chat_response = adapter.TransformResponse(chat_response)
					}

					if len(chat_response.Choices) > 0 {
						return chat_response.Choices[0].Message.Content, response.StatusCode, response_payload, nil
					} else {
						return "", response.StatusCode, response_payload, fmt.Errorf("Session.Summarize: Summarizer returned no choices.")
					}

				} else {
					return "", response.StatusCode, response_payload, err3
				}

			} else {
				return "", 0, nil, err2
			}

		} else {
			return "", 0, nil, err1
		}

	} else {
		return "", 0, nil, err0
	}

}

func (session *Session) summarizeConversation(messages []*schemas.Message, prior_summary string, model string) (string, error) {

	if len(messages) == 0 {

		if strings.TrimSpace(prior_summary) != "" {
			return strings.TrimSpace(prior_summary), nil
		} else {
			return "", fmt.Errorf("Session.Summarize: Nothing to summarize.")
		}

	} else {

		window := session.compactionWindow(model)
		budget := 28000

		if window > 0 {

			reserved := session.Config.Compaction.EffectiveBufferTokens(window) + utils_tokens.EstimateTokens(utils_compaction.SystemPrompt()) + 512
			budget = window - reserved

		}

		if budget < 1024 {
			budget = 1024
		}

		system_prompt := utils_compaction.SystemPrompt()
		validation_retry := false
		budget_retry := false
		correction := false

		for attempt := 0; attempt < 4; attempt++ {

			prompt := utils_compaction.FitTranscriptToBudget(prior_summary, messages, budget)

			if correction == true {
				prompt = prompt + "\n\n" + utils_compaction.CorrectionPrompt()
			}

			content, status, body, err0 := session.summarizeWithModel(system_prompt, prompt, model)

			if err0 == nil && status == 200 {

				normalized := utils_compaction.NormalizeSummary(content)

				if err1 := utils_compaction.ValidateSummary(normalized); err1 == nil {
					return normalized, nil
				} else if validation_retry == false {

					validation_retry = true
					correction = true
					continue

				} else {
					return "", fmt.Errorf("Session.Summarize: Invalid summary format: %s", err1.Error())
				}

			} else if err0 != nil && status != 200 && utils_chat.IsContextLengthError(status, body) == true && budget_retry == false {

				budget = budget / 2

				if budget < 512 {
					budget = 512
				}

				budget_retry = true
				continue

			} else if err0 != nil {
				return "", err0
			} else {
				return "", fmt.Errorf("Session.Summarize: Could not summarize conversation.")
			}

		}

		return "", fmt.Errorf("Session.Summarize: Failed to summarize conversation.")

	}

}

func (session *Session) compactNow(keep_tokens int, allow_all bool, model string) (int, error) {

	session.mutex.RLock()
	messages := append([]*schemas.Message(nil), session.Agent.Messages...)
	var state_copy *types.CompactionState

	if session.Agent.Compaction != nil {

		tmp := *session.Agent.Compaction
		state_copy = &tmp

	}

	session.mutex.RUnlock()

	non_system := utils_compaction.NonSystemMessages(messages)
	start := 0
	prior := ""

	if state_copy != nil {

		start = state_copy.SummarizedCount
		prior = state_copy.Summary

		if start < 0 {
			start = 0
		}

		if start > len(non_system) {
			start = len(non_system)
		}

	}

	candidates := non_system[start:]

	if len(candidates) > 0 {

		cut := utils_compaction.SplitCompactionBoundary(candidates, keep_tokens)

		if allow_all == true && cut <= 0 {
			cut = len(candidates)
		}

		if cut > 0 {

			summary, err0 := session.summarizeConversation(candidates[:cut], prior, model)

			if err0 == nil {

				session.mutex.Lock()

				current_non_system := utils_compaction.NonSystemMessages(session.Agent.Messages)
				same_history := len(session.Agent.Messages) == len(messages) && len(current_non_system) == len(non_system)

				if same_history == true {

					previous_compactions := 0

					if session.Agent.Compaction != nil {
						previous_compactions = session.Agent.Compaction.Compactions
					}

					session.Agent.Compaction = &types.CompactionState{
						Summary:         summary,
						SummarizedCount: start + cut,
						Compactions:     previous_compactions + 1,
						UpdatedAt:       schemas.NewDatetime(),
					}

					session.mutex.Unlock()

					active := session.GetActiveMessages()
					tool_schemas := session.GetToolSchemas()
					estimated := utils_tokens.EstimateRequest(active, tool_schemas)

					session.mutex.Lock()
					session.Agent.ContextUsage.Tokens = estimated
					session.mutex.Unlock()

					session.notifyChange()

					return cut, nil

				} else {

					session.mutex.Unlock()
					return 0, fmt.Errorf("Session.Compact: Conversation changed during compaction.")

				}

			} else {
				return 0, err0
			}

		} else {
			return 0, fmt.Errorf("Session.Compact: %w", ErrorNothingToCompact)
		}

	} else {
		return 0, fmt.Errorf("Session.Compact: %w", ErrorNothingToCompact)
	}

}

func (session *Session) compactIfNeeded() error {

	if session != nil && session.Agent != nil && session.Config != nil && session.Config.Compaction.Auto == true {

		session.mutex.RLock()
		window := session.Agent.ContextUsage.Length
		observed := session.Agent.ContextUsage.Tokens
		session.mutex.RUnlock()

		if window > 0 {

			threshold := session.Config.Compaction.Threshold(window)

			if threshold > 0 {

				active := session.GetActiveMessages()
				tool_schemas := session.GetToolSchemas()
				estimated := utils_tokens.EstimateRequest(active, tool_schemas)
				current := estimated

				if observed > current {
					current = observed
				}

				if current >= threshold {

					model := session.compactionModel()
					_, err0 := session.compactNow(session.Config.Compaction.EffectiveKeepTokens(), false, model)

					if err0 == nil {

						session.Console.Info("Compacted conversation context.")

					} else if errors.Is(err0, ErrorNothingToCompact) == false {

						session.Console.Warn(fmt.Sprintf("> Compaction failed: %s", strings.TrimSpace(err0.Error())))

					}

				}

			}

		}

	}

	return nil

}

func (session *Session) Compact() error {

	if session != nil && session.Agent != nil && session.Config != nil {

		session.mutex.Lock()

		if session.Waiting == false {

			session.Waiting = true
			session.mutex.Unlock()

			defer func() {

				session.mutex.Lock()
				session.Waiting = false
				session.mutex.Unlock()
				session.notifyChange()

				if session.Recovery != nil && session.Agent != nil && agents.IsCoordinatorRole(session.Agent.Role) == true {
					session.Recovery.BackupSession(session)
				}

			}()

			_, err0 := session.compactNow(session.Config.Compaction.EffectiveKeepTokens(), true, session.compactionModel())

			if err0 == nil {

				session.Console.Info("Compacted conversation context.")
				return nil

			} else {
				return err0
			}

		} else {

			session.mutex.Unlock()
			return fmt.Errorf("Session.Compact: Session is busy, waiting for the LLM response.")

		}

	} else {
		return fmt.Errorf("Session.Compact: No session available.")
	}

}

func (session *Session) summaryForSwitch(messages []*schemas.Message) (string, error) {

	session.mutex.RLock()
	var state_copy *types.CompactionState

	if session.Agent != nil && session.Agent.Compaction != nil {

		tmp := *session.Agent.Compaction
		state_copy = &tmp

	}

	session.mutex.RUnlock()

	non_system := utils_compaction.NonSystemMessages(messages)
	start := 0
	prior := ""

	if state_copy != nil {

		start = state_copy.SummarizedCount
		prior = state_copy.Summary

		if start < 0 {
			start = 0
		}

		if start > len(non_system) {
			start = len(non_system)
		}

	}

	candidates := non_system[start:]

	if len(candidates) == 0 {
		return strings.TrimSpace(prior), nil
	} else {
		return session.summarizeConversation(candidates, prior, session.compactionModel())
	}

}

func (session *Session) inferChatCompletions() error {

	// NOTE: Keep retries of polling tools out of the request context.
	session.shrinkToolCalls()

	// NOTE: Compact proactively before approaching the model window.
	_ = session.compactIfNeeded()

	recovered := false

	for {

		err0 := session.inferChatCompletionsOnce()

		if err0 == nil {

			return nil

		} else if errors.Is(err0, ErrorContextLength) == false || recovered == true || session.Config == nil || session.Config.Compaction.Auto == false {

			return err0

		} else {

			_, err1 := session.compactNow(session.Config.Compaction.EffectiveKeepTokens(), true, session.compactionModel())

			if err1 == nil {
				recovered = true
			} else {
				return fmt.Errorf("Session.InferChatCompletions: Context overflow and compaction failed: %s", err1.Error())
			}

		}

	}

}

func (session *Session) inferChatCompletionsOnce() error {

	// NOTE: Resolve provider-specific URLs, model aliases and tokens
	resolved_url := session.Config.ResolveURL(session.Agent.Model, "/chat/completions")
	resolved_model := session.Config.ResolveModel(session.Agent.Model)
	resolved_token := session.Config.ResolveToken(session.Agent.Model)

	tool_schemas := session.GetToolSchemas()

	chat_request := schemas.ChatRequest{
		Model:       resolved_model,
		Temperature: session.Agent.Temperature,
		Messages:    session.GetActiveMessages(),
		Stream:      false,
		Tools:       tool_schemas,
		ToolChoice:  "auto",
		Options:     nil,
		// TODO: How to set Options correctly? Is there an API for this?
		// Options:     &schemas.Options{
		// 	NumContext: 262144,
		// 	NumPredict: 8192,
		// },
	}

	// NOTE: Transform a detached copy via provider-specific Adapters
	chat_request = chat_request.Clone()

	for _, adapter := range session.resolveAdapters() {
		chat_request = adapter.TransformRequest(chat_request)
	}

	request_payload, err0 := json.MarshalIndent(chat_request, "", "\t")

	if session.Config.Debug == true {
		session.Recovery.SnapshotBytes("request", request_payload)
	}

	if err0 == nil {

		response, err2 := utils_chat.ChatRequestWithRetry(
			session.client,
			request_payload,
			resolved_url.String(),
			resolved_token,
		)

		if err2 == nil && response.StatusCode == 200 {

			response_payload, err3 := io.ReadAll(response.Body)
			response.Body.Close()

			if err3 == nil {

				if session.Config.Debug == true {
					session.Recovery.SnapshotBytes("response", response_payload)
				}

				var chat_response schemas.ChatResponse

				err4 := json.Unmarshal(response_payload, &chat_response)

				if err4 == nil {

					// NOTE: Transform Responses via provider-specific Adapters
					chat_response = chat_response.Clone()

					for _, adapter := range session.resolveAdapters() {
						chat_response = adapter.TransformResponse(chat_response)
					}

					session.mutex.Lock()

					if chat_response.Usage != nil && chat_response.Usage.TotalTokens != 0 {

						session.Agent.ContextUsage.Tokens = chat_response.Usage.PromptTokens
						session.Agent.ContextUsage.PromptTokens += chat_response.Usage.PromptTokens
						session.Agent.ContextUsage.CompletionTokens += chat_response.Usage.CompletionTokens
						session.Agent.ContextUsage.TotalTokens += chat_response.Usage.TotalTokens

						pricing, has_pricing := session.Config.ResolvePricing(session.Agent.Model)

						if has_pricing == true {

							cached_tokens := chat_response.Usage.PromptTokensDetails.CachedTokens
							input_tokens := chat_response.Usage.PromptTokens
							output_tokens := chat_response.Usage.CompletionTokens
							cost := 0.0

							if cached_tokens > 0 && pricing.CachedInputPrice > 0 {

								cost += float64(cached_tokens) * pricing.CachedInputPrice
								cost += float64(input_tokens-cached_tokens) * pricing.InputPrice

							} else {
								cost += float64(input_tokens) * pricing.InputPrice
							}

							cost += float64(output_tokens) * pricing.OutputPrice

							session.Agent.ContextUsage.Cost += cost / 1000000.0

						}

					} else {

						active := utils_compaction.BuildActiveMessages(session.Agent.Messages, session.Agent.Compaction)
						session.Agent.ContextUsage.Tokens = utils_tokens.EstimateRequest(active, tool_schemas)

					}

					session.mutex.Unlock()

					if len(chat_response.Choices) > 0 {
						return session.ReceiveChatResponse(chat_response.Choices[0].Message)
					} else {
						return fmt.Errorf("Session.InferChatCompletions: Empty choices, maybe incompatible API?")
					}

				} else {
					return err4
				}

			} else {
				return err3
			}

		} else if err2 == nil && response.StatusCode == 400 {

			response_payload, _ := io.ReadAll(response.Body)
			response.Body.Close()

			if utils_chat.IsContextLengthError(response.StatusCode, response_payload) == false {

				api_error := schemas.Error{}
				err3 := json.Unmarshal(response_payload, &api_error)

				if err3 == nil {
					session.Console.Error(fmt.Sprintf("> API Error: %s", api_error.Error()))
				} else {
					session.Console.Error(fmt.Sprintf("> Unknown Error: \n%s\n", string(response_payload)))
				}

				return fmt.Errorf("Session.InferChatCompletions: Server %s for Model %s is incompatible with OpenAPI /v1 schema.", resolved_url.String(), resolved_model)

			} else {
				return fmt.Errorf("Session.InferChatCompletions: %w: Server %s for Model %s rejected the request: %s", ErrorContextLength, resolved_url.String(), resolved_model, strings.TrimSpace(string(response_payload)))
			}

		} else if err2 == nil && response.StatusCode == 401 {

			response_payload, _ := io.ReadAll(response.Body)
			response.Body.Close()

			api_error := schemas.Error{}
			err3 := json.Unmarshal(response_payload, &api_error)

			if err3 == nil {
				session.Console.Error(fmt.Sprintf("> API Error: %s", api_error.Error()))
			} else {
				session.Console.Error(fmt.Sprintf("> Unknown Error: \n%s\n", string(response_payload)))
			}

			return fmt.Errorf("Session.InferChatCompletions: Server %s for Model %s has invalid authentication token.", resolved_url.String(), resolved_model)

		} else if err2 == nil && response.StatusCode == 402 {

			response_payload, _ := io.ReadAll(response.Body)
			response.Body.Close()

			api_error := schemas.Error{}
			err3 := json.Unmarshal(response_payload, &api_error)

			if err3 == nil {
				session.Console.Error(fmt.Sprintf("> API Error: %s", api_error.Error()))
			} else {
				session.Console.Error(fmt.Sprintf("> Unknown Error: \n%s\n", string(response_payload)))
			}

			return fmt.Errorf("Session.InferChatCompletions: Server %s for Model %s requires a subscription.", resolved_url.String(), resolved_model)

		} else if err2 == nil && response.StatusCode == 403 {

			response_payload, _ := io.ReadAll(response.Body)
			response.Body.Close()

			api_error := schemas.Error{}
			err3 := json.Unmarshal(response_payload, &api_error)

			if err3 == nil {
				session.Console.Error(fmt.Sprintf("> API Error: %s", api_error.Error()))
			} else {
				session.Console.Error(fmt.Sprintf("> Unknown Error: \n%s\n", string(response_payload)))
			}

			return fmt.Errorf("Session.InferChatCompletions: Server %s for Model %s requires a valid authentication token.", resolved_url.String(), resolved_model)

		} else if err2 == nil && response.StatusCode == 404 {

			response.Body.Close()

			return fmt.Errorf("Session.InferChatCompletions: Server %s for Model %s does not recognize the model name.", resolved_url.String(), resolved_model)

		} else if err2 == nil && response.StatusCode == 429 {

			response.Body.Close()

			return fmt.Errorf("Session.InferChatCompletions: Server %s for Model %s usage quota exceeded.", resolved_url.String(), resolved_model)

		} else if err2 != nil {

			return err2

		} else {

			response_payload, _ := io.ReadAll(response.Body)
			response.Body.Close()

			if utils_chat.IsContextLengthError(response.StatusCode, response_payload) == false {

				var api_error schemas.Error
				json.Unmarshal(response_payload, &api_error)

				if api_error.Error() != "" {
					return fmt.Errorf("Session.InferChatCompletions: Server %s returned unexpected HTTP error %d with message %s.", resolved_url.String(), response.StatusCode, api_error.Error())
				} else {
					return fmt.Errorf("Session.InferChatCompletions: Server %s returned unexpected HTTP error %d.", resolved_url.String(), response.StatusCode)
				}

			} else {
				return fmt.Errorf("Session.InferChatCompletions: %w: Server %s for Model %s rejected the request: %s", ErrorContextLength, resolved_url.String(), resolved_model, strings.TrimSpace(string(response_payload)))
			}

		}

	} else {
		return err0
	}

}

func (session *Session) rebindAgentsTool() {

	if session != nil && session.onSwitch != nil {

		tool := session.GetTool("agents.Switch")

		if tool != nil {

			agents_tool, ok := tool.(*tools_agents.Agents)

			if ok == true {
				agents_tool.OnSwitch = session.onSwitch
			}

		}

	}

}

func SessionFromFolder(source string, config *types.Config) (*Session, string, error) {

	bytes, err1 := os.ReadFile(filepath.Join(source, ".exocomp", "session.json"))

	if err1 == nil {

		backup, err2 := ParseSession(bytes)

		if err2 == nil {

			old_playground := ""

			if backup.Config != nil {
				old_playground = backup.Config.Playground
			}

			if config != nil {

				backup.Config.Name = config.Name
				backup.Config.Role = config.Role
				backup.Config.Playground = config.Playground
				backup.Config.Sandbox = config.Sandbox

			}

			return RestoreSession(backup.Config.Playground, *backup, config), old_playground, nil

		} else {
			return nil, "", err2
		}

	} else {
		return nil, "", err1
	}

}
