//go:build wasm

package engine

import "encoding/json"
import app_schemas "exocomp-app/schemas"
import app_types "exocomp-app/types"
import "strings"

import "github.com/cookiengineer/gooey/components/app"

type Session struct {
	Agent   string
	Agents  map[string]*app_types.Agent
	Client  *app.Client
	Config  *app_types.Config
	Console *app_types.Console
	Tools   []app_schemas.Tool
	Waiting bool
}

func NewSession(config *app_types.Config, client *app.Client) *Session {

	session := Session{
		Agent:   "",
		Agents:  make(map[string]*app_types.Agent),
		Config:  config,
		Console: app_types.NewConsole(),
		Tools:   make([]app_schemas.Tool, 0),
		Waiting: false,
		Client:  client,
	}

	return &session

}

// CallTool mirrors `Session.prototype.CallTool` and blocks until the request
// finished. Callers must run it inside a goroutine.
func (session *Session) CallTool(name string, method string, args map[string]any) bool {

	if session.Waiting == true {
		return false
	} else {

		session.Waiting = true

		arguments, err0 := json.Marshal(args)

		if err0 != nil {

			session.Waiting = false
			return false

		}

		full_name := name

		if strings.Contains(full_name, ".") == false {
			full_name = name + "." + method
		}

		payload, err1 := json.Marshal(app_schemas.ToolCall{
			Type: "function",
			Function: app_schemas.ToolCallFunction{
				Name:         full_name,
				ArgumentsRaw: arguments,
			},
		})

		if err1 != nil {

			session.Waiting = false
			return false

		}

		response, err2 := session.Client.Create("/api/session/calltool", payload)

		session.Waiting = false

		if err2 != nil || response == nil {
			return false
		} else {
			return response.OK
		}

	}
}

func (session *Session) GetAgent(name string) *app_types.Agent {

	if name == "" {
		return session.Agents[session.Agent]
	} else {

		agent, ok := session.Agents[name]

		if ok == true {
			return agent
		} else {
			return nil
		}

	}
}

func (session *Session) GetAgents() map[string]*app_types.Agent {
	return session.Agents
}

func (session *Session) GetMessages(from int) []*app_schemas.Message {

	result := make([]*app_schemas.Message, 0)

	agent := session.GetAgent(session.Agent)

	if agent != nil {

		if from < 0 {
			from = 0
		}

		for m := from; m < len(agent.Messages); m++ {
			result = append(result, agent.Messages[m])
		}

	}

	return result

}

func (session *Session) GetToolNames() []string {

	result := make([]string, 0)

	for _, tool := range session.Tools {
		result = append(result, tool.Function.Name)
	}

	return result

}

func (session *Session) GetToolSchema(name string) *app_schemas.Tool {

	for t := 0; t < len(session.Tools); t++ {

		if session.Tools[t].Function.Name == name {
			return &session.Tools[t]
		}

	}

	return nil

}

func (session *Session) ReceiveAgent(agent *app_types.Agent) bool {

	if agent == nil {
		return false
	} else {

		session.Agents[agent.Name] = agent

		if session.Agent == "" && agent.Name == session.Config.Name {
			session.Agent = agent.Name
		}

		return true

	}
}

// Compact requests manual context compaction from the web API and blocks
// until the request finished. Callers must run it inside a goroutine.
func (session *Session) Compact() bool {

	if session.Waiting == true {
		return false
	} else {

		session.Waiting = true

		response, err0 := session.Client.Create("/api/session/compact", []byte("{}"))

		session.Waiting = false

		if err0 != nil || response == nil {
			return false
		} else {
			return response.OK
		}

	}

}

// SendChatRequest mirrors `Session.prototype.SendChatRequest` and blocks until
// the request finished. Callers must run it inside a goroutine.
func (session *Session) SendChatRequest(message *app_schemas.Message) bool {

	if session.Waiting == true {
		return false
	} else {

		session.Waiting = true

		payload, err0 := json.Marshal(message)

		if err0 != nil {

			session.Waiting = false
			return false

		}

		response, err1 := session.Client.Create("/api/session/sendchatrequest", payload)

		session.Waiting = false

		if err1 != nil || response == nil {
			return false
		} else {
			return response.OK
		}

	}
}

func (session *Session) SetAgent(agent string) bool {

	if agent == "" {
		return false
	} else {

		session.Agent = agent

		return true

	}
}

func (session *Session) Update() {

	session.UpdateConfig()
	session.UpdateAgents()

}

// UpdateConfig refreshes the public session configuration. It mutates the
// existing Config instance so controller references stay valid.
func (session *Session) UpdateConfig() bool {

	response, err := session.Client.Read("/api/session/config")

	if err != nil || response == nil {
		return false
	} else {

		err = json.Unmarshal(response.Body, session.Config)

		return err == nil

	}

}

// UpdateAgents mirrors `Session.prototype.UpdateAgents` and blocks until the
// request finished. Callers must run it inside a goroutine.
func (session *Session) UpdateAgents() {

	response, err := session.Client.Read("/api/session/agents")

	if err != nil || response == nil {
		return
	}

	agents := make([]*app_types.Agent, 0)
	err = json.Unmarshal(response.Body, &agents)

	if err != nil {
		return
	}

	session.Agents = make(map[string]*app_types.Agent)

	for _, agent := range agents {

		if agent != nil {
			session.Agents[agent.Name] = agent
		}

	}

	previous := session.Agent
	session.Agent = ""

	if _, ok := session.Agents[previous]; ok == true {
		session.Agent = previous
	}

	if session.Agent == "" && session.Config != nil {

		if _, ok := session.Agents[session.Config.Name]; ok == true {
			session.Agent = session.Config.Name
		}

	}

	if session.Agent == "" && len(agents) > 0 {
		session.Agent = agents[0].Name
	}

}

// UpdateTools mirrors `Session.prototype.UpdateTools` and blocks until the
// request finished. Callers must run it inside a goroutine.
func (session *Session) UpdateTools() {

	response, err := session.Client.Read("/api/session/tools")

	if err != nil || response == nil {
		return
	}

	tools := make([]app_schemas.Tool, 0)
	err = json.Unmarshal(response.Body, &tools)

	if err != nil {
		return
	}

	session.Tools = session.Tools[:0]

	for _, tool := range tools {
		session.Tools = append(session.Tools, tool)
	}

}

// UpdateQuestions returns the currently pending human questions from the
// server-side session. Unlike GetUnansweredQuestions, it is backed by the
// authoritative humans tool state, not by scanning chat messages.
func (session *Session) UpdateQuestions() []*app_types.Question {

	response, err0 := session.Client.Read("/api/session/questions")

	if err0 != nil || response == nil {
		return []*app_types.Question{}
	} else {

		result := make([]*app_types.Question, 0)
		err1 := json.Unmarshal(response.Body, &result)

		if err1 == nil {
			return result
		} else {
			return []*app_types.Question{}
		}

	}

}

// AnswerQuestion answers a pending human question by ID. It deliberately does
// not check Waiting, because humans.Ask blocks the chat request that produced
// the question.
func (session *Session) AnswerQuestion(id string, answer string) bool {

	if id == "" {
		return false
	} else {

		payload, err0 := json.Marshal(map[string]string{
			"id":     id,
			"answer": answer,
		})

		if err0 == nil {

			response, err1 := session.Client.Create("/api/session/answer", payload)

			if err1 != nil || response == nil {
				return false
			} else {
				return response.OK
			}

		} else {
			return false
		}

	}
}
