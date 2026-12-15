//go:build wasm

package components

import app_types "exocomp-app/types"
import utils_fmt "exocomp-app/utils/fmt"
import "fmt"
import "sort"
import "strconv"
import "strings"
import "time"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type AgentTimeline struct {
	Component   *components.Component `json:"component"`
	agents      []*app_types.Agent    `json:"-"`
	empty       string                `json:"-"`
	initialized bool                  `json:"-"`
	events      *timelineEvents       `json:"-"`
}

func NewAgentTimeline() *AgentTimeline {

	element := dom.GetDocument().CreateElement("agent-timeline")
	component := components.NewComponent(element)

	return &AgentTimeline{
		Component: &component,
		agents:    make([]*app_types.Agent, 0),
	}

}

func (timeline *AgentTimeline) SetAgents(agents []*app_types.Agent) {

	timeline.agents = agents
	timeline.Render()

}

func (timeline *AgentTimeline) Disable() bool {
	return false
}

func (timeline *AgentTimeline) Enable() bool {
	return false
}

func (timeline *AgentTimeline) SetScheduler(scheduler interfaces.Scheduler) {

	if timeline.Component != nil {
		timeline.Component.SetScheduler(scheduler)
	}

}

func (timeline *AgentTimeline) timeRange(agents []*app_types.Agent) (time.Time, time.Time) {

	start := time.Time{}
	end := time.Time{}
	now := timeline.now()
	has_working := false

	for _, agent := range agents {

		if agent == nil {
			continue
		}

		if agent.StartedAt.IsZero() == false {

			if start.IsZero() == true || agent.StartedAt.Time.Before(start) == true {
				start = agent.StartedAt.Time
			}

			if end.IsZero() == true || agent.StartedAt.Time.After(end) == true {
				end = agent.StartedAt.Time
			}

		}

		if agent.FinishedAt.IsZero() == false {

			if start.IsZero() == true || agent.FinishedAt.Time.Before(start) == true {
				start = agent.FinishedAt.Time
			}

			if end.IsZero() == true || agent.FinishedAt.Time.After(end) == true {
				end = agent.FinishedAt.Time
			}

		}

		if agent.Status == "working" || agent.Status == "planning" {
			has_working = true
		}

		for _, message := range agent.Messages {

			if message != nil && message.Created.IsZero() == false {

				if start.IsZero() == true || message.Created.Time.Before(start) == true {
					start = message.Created.Time
				}

				if end.IsZero() == true || message.Created.Time.After(end) == true {
					end = message.Created.Time
				}

			}

		}

	}

	if start.IsZero() == true {
		start = now
	}

	if end.IsZero() == true || end.Before(start) == true {
		end = start
	}

	if has_working == true && now.After(end) == true {
		end = now
	}

	if end.Equal(start) == true {
		end = start.Add(time.Second)
	}

	return start, end

}

func (timeline *AgentTimeline) now() time.Time {

	now := time.Now()

	return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.UTC)

}

func (timeline *AgentTimeline) position(value time.Time, start time.Time, end time.Time, chart_x float64, chart_width float64) float64 {

	duration := end.Sub(start).Seconds()

	if duration <= 0 {
		return chart_x
	} else {

		offset := value.Sub(start).Seconds()
		ratio := offset / duration

		if ratio < 0 {
			ratio = 0
		} else if ratio > 1 {
			ratio = 1
		}

		return chart_x + ratio*chart_width

	}

}

func (timeline *AgentTimeline) Mount() bool {

	if timeline.Component == nil || timeline.Component.Element == nil {
		return false
	} else {

		empty := strings.TrimSpace(timeline.Component.Element.GetAttribute("data-empty"))

		if empty != "" {
			timeline.empty = empty
		}

		timeline.Component.InitEvent("select-record")
		timeline.events = newTimelineEvents(timeline.Component)
		timeline.events.Attach(timeline.Component)

		return true

	}
}

func (timeline *AgentTimeline) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && timeline.Component != nil && timeline.Component.Element != nil {

		if utils.MatchesQuery(timeline.Component.Element, selectors[0]) == true {
			return timeline
		}

	}

	return nil

}

func (timeline *AgentTimeline) Render() *dom.Element {

	if timeline.Component == nil || timeline.Component.Element == nil {
		return nil
	} else {

		agents := make([]*app_types.Agent, 0, len(timeline.agents))

		for _, agent := range timeline.agents {

			if agent != nil {
				agents = append(agents, agent)
			}

		}

		sort.SliceStable(agents, func(a int, b int) bool {

			start_a := agents[a].StartedAt.Time
			start_b := agents[b].StartedAt.Time

			if start_a.Equal(start_b) == false {
				return start_a.Before(start_b)
			} else {
				return agents[a].Name < agents[b].Name
			}

		})

		if len(agents) == 0 {

			empty := timeline.empty

			if empty == "" {
				empty = "No agents recorded yet."
			}

			timeline.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return timeline.Component.Element

		}

		range_start, range_end := timeline.timeRange(agents)
		now := timeline.now()
		lane_height := 56.0
		top_margin := 32.0
		bottom_margin := 16.0
		label_width := 220.0
		chart_x := label_width
		chart_width := 940.0
		width := chart_x + chart_width + 20.0
		height := top_margin + float64(len(agents))*lane_height + bottom_margin

		html := "<div class=\"timeline-scroll\">"
		html += "<div class=\"timeline-legend\">"
		html += "<span data-role=\"system\">system</span>"
		html += "<span data-role=\"assistant\">assistant</span>"
		html += "<span data-role=\"user\">user</span>"
		html += "<span data-role=\"tool\">tool</span>"
		html += "<span data-role=\"reasoning\">reasoning</span>"
		html += "<span data-role=\"spawn\">spawn</span>"
		html += "<span data-role=\"blocking\">blocking</span>"
		html += "<span data-role=\"error\">error</span>"
		html += "</div>"

		html += "<svg class=\"timeline-svg\" viewBox=\"0 0 " + fmt.Sprintf("%.0f", width) + " " + fmt.Sprintf("%.0f", height) + "\" role=\"img\" aria-label=\"Agent work timeline\">"

		ticks := 6

		for tick := 0; tick < ticks; tick = tick + 1 {

			ratio := float64(tick) / float64(ticks-1)
			x := chart_x + ratio*chart_width
			moment := range_start.Add(time.Duration(ratio * float64(range_end.Sub(range_start))))
			label := moment.Format("15:04:05")

			if range_end.Sub(range_start) > 24*time.Hour {
				label = moment.Format("01-02 15:04")
			}

			html += "<line class=\"timeline-grid\" x1=\"" + fmt.Sprintf("%.2f", x) + "\" y1=\"" + fmt.Sprintf("%.2f", top_margin-8) + "\" x2=\"" + fmt.Sprintf("%.2f", x) + "\" y2=\"" + fmt.Sprintf("%.2f", height-bottom_margin) + "\"/>"
			html += "<text class=\"timeline-tick\" x=\"" + fmt.Sprintf("%.2f", x) + "\" y=\"16\" text-anchor=\"middle\">" + utils_fmt.SanitizeContent(label) + "</text>"

		}

		agent_indexes := make(map[string]int)

		for index, agent := range agents {
			agent_indexes[agent.Name] = index
		}

		for index, agent := range agents {

			lane_y := top_margin + float64(index)*lane_height
			status := agent.Status

			if status == "" {
				status = "unknown"
			}

			start_time := agent.StartedAt.Time

			if start_time.IsZero() == true {
				start_time = range_start
			}

			end_time := agent.FinishedAt.Time

			if end_time.IsZero() == true || agent.Status == "working" || agent.Status == "planning" {
				end_time = range_end
			}

			if end_time.Before(start_time) == true {
				end_time = start_time
			}

			x_start := timeline.position(start_time, range_start, range_end, chart_x, chart_width)
			x_end := timeline.position(end_time, range_start, range_end, chart_x, chart_width)

			if x_end-x_start < 2 {
				x_end = x_start + 2
			}

			html += "<g class=\"agent-lane\" data-status=\"" + utils_fmt.SanitizeContent(status) + "\">"
			html += "<rect class=\"timeline-lane-bg\" x=\"0\" y=\"" + fmt.Sprintf("%.2f", lane_y) + "\" width=\"" + fmt.Sprintf("%.0f", width) + "\" height=\"" + fmt.Sprintf("%.0f", lane_height) + "\"/>"
			html += "<text class=\"timeline-agent-name\" x=\"12\" y=\"" + fmt.Sprintf("%.2f", lane_y+23) + "\">" + utils_fmt.SanitizeContent(agent.Name) + "</text>"
			html += "<text class=\"timeline-agent-detail\" x=\"12\" y=\"" + fmt.Sprintf("%.2f", lane_y+40) + "\">" + utils_fmt.SanitizeContent(agent.Role+" · "+status) + "</text>"
			html += "<rect class=\"agent-bar\" data-key=\"" + utils_fmt.SanitizeContent(agent.Name+"|agent") + "\" x=\"" + fmt.Sprintf("%.2f", x_start) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+22) + "\" width=\"" + fmt.Sprintf("%.2f", x_end-x_start) + "\" height=\"8\" rx=\"2\"/>"

			result_by_id := make(map[string]*struct {
				created time.Time
				content string
			})

			for _, message := range agent.Messages {

				if message != nil && message.Role == "tool" && message.ToolCallID != "" {

					entry := &struct {
						created time.Time
						content string
					}{
						created: message.Created.Time,
						content: message.Content,
					}

					result_by_id[message.ToolCallID] = entry

				}

			}

			for message_index, message := range agent.Messages {

				if message == nil || message.Created.IsZero() == true {
					continue
				}

				role := message.Role

				if role == "" {
					role = "assistant"
				}

				x := timeline.position(message.Created.Time, range_start, range_end, chart_x, chart_width)
				key := agent.Name + "|message|" + strconv.Itoa(message_index)

				html += "<rect class=\"timeline-message\" data-role=\"" + utils_fmt.SanitizeContent(role) + "\" data-key=\"" + utils_fmt.SanitizeContent(key) + "\" x=\"" + fmt.Sprintf("%.2f", x) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+15) + "\" width=\"3\" height=\"18\"/>"

				if message.ReasoningContent != "" {
					html += "<rect class=\"timeline-message\" data-role=\"reasoning\" data-key=\"" + utils_fmt.SanitizeContent(key) + "\" x=\"" + fmt.Sprintf("%.2f", x+4) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+17) + "\" width=\"2\" height=\"14\"/>"
				}

				if message.Role == "assistant" && len(message.ToolCalls) > 0 {

					cursor := message.Created.Time

					for tool_index, tool_call := range message.ToolCalls {

						tool_name := tool_call.Function.Name
						result := result_by_id[tool_call.ID]
						call_end := cursor

						if result != nil && result.created.IsZero() == false {
							call_end = result.created
						} else if agent.Status == "working" || agent.Status == "planning" {
							call_end = now
						}

						if call_end.Before(cursor) == true {
							call_end = cursor
						}

						call_kind := "call"
						is_blocking := tool_name == "agents.Wait" || tool_name == "humans.Ask" || tool_name == "humans.Choose" || tool_name == "humans.AskPermission" || tool_name == "agents.Answer"

						if tool_name == "agents.Hire" {
							call_kind = "spawn"
						} else if is_blocking == true {
							call_kind = "blocking"
						}

						has_error := false

						if result != nil && strings.HasPrefix(result.content, "Error:") == true {

							call_kind = "error"
							has_error = true

						}

						call_x_start := timeline.position(cursor, range_start, range_end, chart_x, chart_width)
						call_x_end := timeline.position(call_end, range_start, range_end, chart_x, chart_width)

						if call_x_end-call_x_start < 2 {
							call_x_end = call_x_start + 2
						}

						call_key := agent.Name + "|tool|" + strconv.Itoa(message_index) + "|" + strconv.Itoa(tool_index)

						html += "<rect class=\"timeline-tool-call\" data-kind=\"" + call_kind + "\" data-key=\"" + utils_fmt.SanitizeContent(call_key) + "\" x=\"" + fmt.Sprintf("%.2f", call_x_start) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+37) + "\" width=\"" + fmt.Sprintf("%.2f", call_x_end-call_x_start) + "\" height=\"9\" rx=\"2\"/>"

						if tool_name == "agents.Hire" && has_error == false && result != nil {

							const marker = "Agent \""
							start_index := strings.Index(result.content, marker)

							if start_index >= 0 {

								rest := result.content[start_index+len(marker):]
								end_index := strings.Index(rest, "\"")

								if end_index > 0 {

									child_name := rest[:end_index]
									child_index, ok := agent_indexes[child_name]

									if ok == true {

										child := agents[child_index]
										child_start := child.StartedAt.Time

										if child_start.IsZero() == false {

											child_x := timeline.position(child_start, range_start, range_end, chart_x, chart_width)
											parent_x := call_x_start
											parent_y := lane_y + 41.5
											child_y := top_margin + float64(child_index)*lane_height + 26
											mid_y := (parent_y + child_y) / 2

											html += "<path class=\"timeline-spawn-link\" d=\"M " + fmt.Sprintf("%.2f", parent_x) + " " + fmt.Sprintf("%.2f", parent_y) + " C " + fmt.Sprintf("%.2f", parent_x+30) + " " + fmt.Sprintf("%.2f", mid_y) + ", " + fmt.Sprintf("%.2f", child_x-30) + " " + fmt.Sprintf("%.2f", mid_y) + ", " + fmt.Sprintf("%.2f", child_x) + " " + fmt.Sprintf("%.2f", child_y) + "\"/>"

										}

									}

								}

							}

						}

						if call_end.After(cursor) == true {
							cursor = call_end
						}

					}

				}

			}

			if agent.FinishedAt.IsZero() == false {

				finish_x := timeline.position(agent.FinishedAt.Time, range_start, range_end, chart_x, chart_width)
				html += "<line class=\"timeline-finish\" data-status=\"" + utils_fmt.SanitizeContent(status) + "\" x1=\"" + fmt.Sprintf("%.2f", finish_x) + "\" y1=\"" + fmt.Sprintf("%.2f", lane_y+12) + "\" x2=\"" + fmt.Sprintf("%.2f", finish_x) + "\" y2=\"" + fmt.Sprintf("%.2f", lane_y+48) + "\"/>"

			}

			html += "</g>"

		}

		html += "</svg></div>"
		timeline.Component.Element.SetInnerHTML(html)

		return timeline.Component.Element

	}
}

func (timeline *AgentTimeline) String() string {

	if timeline.Component == nil || timeline.Component.Element == nil {
		return ""
	} else {

		return "<agent-timeline>" + timeline.Component.Element.InnerHTML + "</agent-timeline>"

	}
}

func (timeline *AgentTimeline) Unmount() bool {

	if timeline.events != nil {

		timeline.events.Detach(timeline.Component)
		timeline.events = nil

	}

	return true

}
