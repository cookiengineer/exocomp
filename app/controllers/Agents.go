//go:build wasm

package controllers

import "encoding/json"
import app_components "exocomp-app/components"
import app_types "exocomp-app/types"
import "fmt"
import "strconv"
import "strings"
import "time"

import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/app"
import "github.com/cookiengineer/gooey/components/interfaces"

type Agents struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Timeline        *app_components.AgentTimeline
	Sidebar         *app_components.AgentsSidebar
	Dialog          *detailDialog
	Reports         []*app_types.Agent
	visible_reports []*app_types.Agent
	Query           string
	Status          string
	running         bool
	generation      int

	filterListener *components.EventListener
	selectListener *components.EventListener
}

func NewAgents(main *app.Main, view interfaces.View, config *app_types.Config) *Agents {

	var timeline *app_components.AgentTimeline = nil
	var sidebar *app_components.AgentsSidebar = nil

	if view != nil {

		if component := view.Query("section > agent-timeline"); component != nil {
			timeline, _ = components.UnwrapComponent[*app_components.AgentTimeline](component)
		}

		if component := view.Query("section > agents-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.AgentsSidebar](component)
		}

	}

	return &Agents{
		Main:     main,
		Config:   config,
		View:     view,
		Timeline: timeline,
		Sidebar:  sidebar,
		Dialog:   newDetailDialog(view, "agent-detail"),
		Reports:  make([]*app_types.Agent, 0),
		Status:   "all",
		running:  false,
	}

}

func (agents *Agents) Name() string {
	return "agents"
}

func (agents *Agents) Enter() bool {

	renderNavigationRole(agents.Main, agents.Config)

	agents.Dialog.Attach()

	if agents.Sidebar != nil {

		agents.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				agents.Query = value
				agents.Render()

			} else if name == "status" {

				agents.Status = value
				agents.Render()

			} else if name == "zoom" {

				zoom := 1.0

				if value != "fit" && value != "" {

					parsed, err := strconv.ParseFloat(value, 64)

					if err == nil {
						zoom = parsed
					}

				}

				if agents.Timeline != nil {
					agents.Timeline.SetZoom(zoom)
				}

			}

		}, false)

		agents.Sidebar.Component.AddEventListener("change-filter", agents.filterListener)

	}

	if agents.Timeline != nil {

		agents.selectListener = components.ToEventListener(func(event string, attributes map[string]any) {

			key, _ := attributes["key"].(string)

			if key != "" {
				agents.showRecord(key)
			}

		}, false)

		agents.Timeline.Component.AddEventListener("select-record", agents.selectListener)

	}

	agents.Render()

	agents.running = true
	agents.generation = agents.generation + 1

	go agents.loop(agents.generation)

	return true

}

func (agents *Agents) Leave() bool {

	agents.running = false
	agents.Dialog.Detach()

	if agents.Sidebar != nil && agents.filterListener != nil {

		agents.Sidebar.Component.RemoveEventListener("change-filter", agents.filterListener)
		agents.filterListener = nil

	}

	if agents.Timeline != nil && agents.selectListener != nil {

		agents.Timeline.Component.RemoveEventListener("select-record", agents.selectListener)
		agents.selectListener = nil

	}

	return true

}

func (agents *Agents) Update() {

	agents.fetchReports()
	agents.Render()

}

func (agents *Agents) Render() {

	if agents.Timeline == nil {
		return
	}

	visible := agents.visible()
	agents.visible_reports = visible
	agents.Timeline.SetAgents(visible)

}

func (agents *Agents) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for agents.running == true && agents.generation == generation {

		agents.Update()
		time.Sleep(2 * time.Second)

	}

}

func (agents *Agents) fetchReports() {

	response, err := agents.Main.Client.Read("/api/session/agents")

	if err != nil || response == nil {
		return
	}

	reports := make([]*app_types.Agent, 0)

	if json.Unmarshal(response.Body, &reports) != nil {
		return
	}

	agents.Reports = reports

}

func (agents *Agents) visible() []*app_types.Agent {

	query := strings.ToLower(strings.TrimSpace(agents.Query))
	result := make([]*app_types.Agent, 0)

	for _, report := range agents.Reports {

		if report == nil {
			continue
		}

		if agents.Status != "all" && agents.Status != "" && report.Status != agents.Status {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(strings.Join([]string{
				report.Name,
				report.Role,
				report.Status,
				report.Description,
				report.Model,
				report.Sandbox,
			}, " "))

			if strings.Contains(haystack, query) == false {
				continue
			}

		}

		result = append(result, report)

	}

	return result

}

func (agents *Agents) agentByName(name string) *app_types.Agent {

	for _, agent := range agents.Reports {

		if agent != nil && agent.Name == name {
			return agent
		}

	}

	return nil

}

func (agents *Agents) showRecord(key string) {

	parts := strings.Split(key, "|")

	if len(parts) < 2 {
		return
	}

	agent := agents.agentByName(parts[0])

	if agent == nil {
		return
	}

	if parts[1] == "agent" {
		agents.showAgent(agent)
	} else if parts[1] == "message" && len(parts) >= 3 {

		index, err := strconv.Atoi(parts[2])

		if err == nil && index >= 0 && index < len(agent.Messages) {
			agents.showMessage(agent, index)
		}

	} else if parts[1] == "messages" && len(parts) >= 3 {

		index_parts := strings.Split(parts[2], ",")
		indexes := make([]int, 0, len(index_parts))

		for _, part := range index_parts {

			index, err := strconv.Atoi(part)

			if err == nil && index >= 0 && index < len(agent.Messages) {
				indexes = append(indexes, index)
			}

		}

		agents.showMessages(agent, indexes)

	} else if parts[1] == "tool" && len(parts) >= 4 {

		index, err := strconv.Atoi(parts[2])
		tool_index, err2 := strconv.Atoi(parts[3])

		if err == nil && err2 == nil && index >= 0 && index < len(agent.Messages) {
			agents.showToolCall(agent, index, tool_index)
		}

	}

}

func (agents *Agents) showAgent(agent *app_types.Agent) {

	if agent == nil {
		return
	}

	started := ""
	finished := ""

	if agent.StartedAt.IsZero() == false {
		started = agent.StartedAt.Format("2006-01-02 15:04:05")
	}

	if agent.FinishedAt.IsZero() == false {
		finished = agent.FinishedAt.Format("2006-01-02 15:04:05")
	}

	work_report := ""

	for index := len(agent.Messages) - 1; index >= 0; index = index - 1 {

		message := agent.Messages[index]

		if message != nil && message.Role == "tool" && strings.HasPrefix(message.Content, "agents.Quit: Work Report\n") == true {

			work_report = strings.TrimSpace(strings.TrimPrefix(message.Content, "agents.Quit: Work Report\n"))
			break

		}

	}

	record := detailRecord{}
	record.Add("Name", agent.Name)
	record.Add("Role", agent.Role)
	record.Add("Status", agent.Status)
	record.Add("Description", agent.Description)
	record.Add("Model", agent.Model)
	record.Add("Harness", agent.Harness)
	record.Add("Sandbox", agent.Sandbox)
	record.Add("Started", started)
	record.Add("Finished", finished)
	record.Add("Context", fmt.Sprintf("%d / %d tokens", agent.ContextUsage.Tokens, agent.ContextUsage.Length))
	record.Add("Work Report", work_report)

	agents.Dialog.Show("Agent · "+agent.Name, record.HTML())

}

func (agents *Agents) showMessage(agent *app_types.Agent, index int) {

	message := agent.Messages[index]

	if message == nil {
		return
	}

	created := ""

	if message.Created.IsZero() == false {
		created = message.Created.Format("2006-01-02 15:04:05")
	}

	record := detailRecord{}
	record.Add("Agent", agent.Name)
	record.Add("Role", message.Role)
	record.Add("Created", created)
	record.Add("Tool Name", message.ToolName)
	record.Add("Tool Call ID", message.ToolCallID)
	record.Add("Content", message.Content)

	if message.ReasoningContent != "" {
		record.Add("Reasoning", message.ReasoningContent)
	}

	agents.Dialog.Show("Message · "+message.Role, record.HTML())

}

func (agents *Agents) showMessages(agent *app_types.Agent, indexes []int) {

	if agent == nil || len(indexes) == 0 {
		return
	}

	record := detailRecord{}
	count := 0

	for _, index := range indexes {

		if index < 0 || index >= len(agent.Messages) {
			continue
		}

		message := agent.Messages[index]

		if message == nil {
			continue
		}

		count = count + 1
		created := ""

		if message.Created.IsZero() == false {
			created = message.Created.Format("2006-01-02 15:04:05")
		}

		value := message.Role

		if created != "" {
			value = value + " · " + created
		}

		if message.ToolName != "" {
			value = value + " · " + message.ToolName
		}

		if message.Content != "" {
			value = value + "\n" + message.Content
		}

		if message.ReasoningContent != "" {
			value = value + "\n[reasoning]\n" + message.ReasoningContent
		}

		record.Add("Message "+strconv.Itoa(count), value)

	}

	if count > 0 {
		agents.Dialog.Show("Messages · "+agent.Name, record.HTML())
	}

}

func (agents *Agents) showToolCall(agent *app_types.Agent, index int, tool_index int) {

	message := agent.Messages[index]

	if message == nil || tool_index < 0 || tool_index >= len(message.ToolCalls) {
		return
	}

	tool_call := message.ToolCalls[tool_index]
	created := ""

	if message.Created.IsZero() == false {
		created = message.Created.Format("2006-01-02 15:04:05")
	}

	result_text := ""
	result_time := ""
	result_error := "no"

	for _, candidate := range agent.Messages {

		if candidate != nil && candidate.Role == "tool" && candidate.ToolCallID == tool_call.ID {

			result_text = candidate.Content

			if candidate.Created.IsZero() == false {
				result_time = candidate.Created.Format("2006-01-02 15:04:05")
			}

			if strings.HasPrefix(candidate.Content, "Error:") == true {
				result_error = "yes"
			}

			break

		}

	}

	record := detailRecord{}
	record.Add("Agent", agent.Name)
	record.Add("Tool", tool_call.Function.Name)
	record.Add("Created", created)
	record.Add("Arguments", string(tool_call.Function.ArgumentsRaw))
	record.Add("Result Time", result_time)
	record.Add("Error", result_error)
	record.Add("Result", result_text)

	agents.Dialog.Show("Tool Call · "+tool_call.Function.Name, record.HTML())

}
