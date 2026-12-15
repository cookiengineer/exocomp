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

type timelineEvent struct {
	agent_index   int
	message_index int
	role          string
	created       time.Time
	tool_calls    int
}

type timelineSequence struct {
	start           time.Time
	end             time.Time
	reason          string
	gap_before      time.Duration
	gap_x           float64
	gap_width       float64
	x               float64
	width           float64
	times           []time.Time
	events          []timelineEvent
	interval_widths []float64
}

type AgentTimeline struct {
	Component   *components.Component `json:"component"`
	agents      []*app_types.Agent    `json:"-"`
	empty       string                `json:"-"`
	zoom        float64               `json:"-"`
	initialized bool                  `json:"-"`
	scroll      *dom.Element          `json:"-"`
	canvas      *dom.Element          `json:"-"`
	last_markup string                `json:"-"`
	events      *timelineEvents       `json:"-"`
}

func NewAgentTimeline() *AgentTimeline {

	element := dom.GetDocument().CreateElement("agent-timeline")
	component := components.NewComponent(element)

	return &AgentTimeline{
		Component: &component,
		agents:    make([]*app_types.Agent, 0),
		zoom:      1.0,
	}

}

func (timeline *AgentTimeline) SetAgents(agents []*app_types.Agent) {

	timeline.agents = agents
	timeline.Render()

}

func (timeline *AgentTimeline) SetZoom(zoom float64) {

	if zoom < 1.0 {
		zoom = 1.0
	} else if zoom > 8.0 {
		zoom = 8.0
	}

	timeline.zoom = zoom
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

func (timeline *AgentTimeline) now() time.Time {

	now := time.Now()

	return time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.UTC)

}

func (timeline *AgentTimeline) collectEvents(agents []*app_types.Agent) []timelineEvent {

	events := make([]timelineEvent, 0)

	for agent_index, agent := range agents {

		if agent == nil {
			continue
		}

		for message_index, message := range agent.Messages {

			if message != nil && message.Created.IsZero() == false {

				role := message.Role

				if role == "" {
					role = "assistant"
				}

				events = append(events, timelineEvent{
					agent_index:   agent_index,
					message_index: message_index,
					role:          role,
					created:       message.Created.Time,
					tool_calls:    len(message.ToolCalls),
				})

			}

		}

	}

	sort.SliceStable(events, func(a int, b int) bool {

		if events[a].created.Equal(events[b].created) == false {
			return events[a].created.Before(events[b].created)
		} else if events[a].agent_index != events[b].agent_index {
			return events[a].agent_index < events[b].agent_index
		} else {
			return events[a].message_index < events[b].message_index
		}

	})

	return events

}

func (timeline *AgentTimeline) partitionEvents(events []timelineEvent) []timelineSequence {

	const gap_threshold = 30 * time.Second

	sequences := make([]timelineSequence, 0)
	current := timelineSequence{}
	has_current := false
	has_tool_result := false

	for index, event := range events {

		start_new := false
		reason := ""

		if index == 0 {

			start_new = true
			reason = "start"

		} else if event.created.Sub(events[index-1].created) > gap_threshold {

			start_new = true
			reason = "gap"

		} else if event.role == "user" {

			start_new = true
			reason = "prompt"

		} else if event.role == "assistant" && has_tool_result == true {

			start_new = true
			reason = "tool_round"

		}

		if start_new == true {

			if has_current == true {
				sequences = append(sequences, current)
			}

			gap := time.Duration(0)

			if has_current == true && event.created.After(current.end) == true {
				gap = event.created.Sub(current.end)
			}

			current = timelineSequence{
				start:      event.created,
				end:        event.created,
				reason:     reason,
				gap_before: gap,
				times:      []time.Time{event.created},
				events:     []timelineEvent{event},
			}

			has_current = true
			has_tool_result = false

		} else {

			if event.created.After(current.end) == true {
				current.end = event.created
			}

			if len(current.times) == 0 || current.times[len(current.times)-1].Equal(event.created) == false {
				current.times = append(current.times, event.created)
			}

			current.events = append(current.events, event)

		}

		if event.role == "tool" {
			has_tool_result = true
		} else if event.role == "assistant" {
			has_tool_result = false
		}

	}

	if has_current == true {
		sequences = append(sequences, current)
	}

	return sequences

}

func (timeline *AgentTimeline) layoutSequences(sequences []timelineSequence) float64 {

	const label_width = 220.0
	const sequence_spacing = 16.0
	const gap_width = 48.0
	const right_padding = 20.0
	const padding = 18.0
	const min_sequence_width = 200.0
	const min_slot = 30.0
	const max_slot = 140.0
	const pixels_per_second = 4.0
	const min_points_width = 26.0

	x := label_width

	for index := range sequences {

		sequence := &sequences[index]

		if index > 0 {

			if sequence.reason == "gap" && sequence.gap_before > 0 {

				sequence.gap_x = x
				sequence.gap_width = gap_width
				x = x + gap_width

			} else {

				sequence.gap_x = 0
				sequence.gap_width = 0
				x = x + sequence_spacing

			}

		}

		point_counts := make(map[int]int)
		max_points := 0

		for _, event := range sequence.events {
			point_counts[event.agent_index] = point_counts[event.agent_index] + 1 + event.tool_calls
		}

		for _, count := range point_counts {

			if count > max_points {
				max_points = count
			}

		}

		raw_widths := make([]float64, 0)
		raw_total := 0.0

		for index := 0; index+1 < len(sequence.times); index = index + 1 {

			seconds := sequence.times[index+1].Sub(sequence.times[index]).Seconds()
			width := seconds * pixels_per_second

			if width < min_slot {
				width = min_slot
			} else if width > max_slot {
				width = max_slot
			}

			raw_widths = append(raw_widths, width)
			raw_total = raw_total + width

		}

		base_width := (raw_total + 2*padding) * timeline.zoom
		min_width := min_sequence_width * timeline.zoom
		points_width := (float64(max_points)*min_points_width + 2*padding) * timeline.zoom
		width := base_width

		if width < min_width {
			width = min_width
		}

		if width < points_width {
			width = points_width
		}

		content_width := width - 2*padding
		scaled_widths := make([]float64, len(raw_widths))

		if raw_total > 0 && content_width > 0 {

			factor := content_width / raw_total

			for index, raw_width := range raw_widths {
				scaled_widths[index] = raw_width * factor
			}

		}

		sequence.x = x
		sequence.width = width
		sequence.interval_widths = scaled_widths

		x = x + width

	}

	return x + right_padding

}

func (timeline *AgentTimeline) positionInSequence(sequence *timelineSequence, value time.Time) float64 {

	if len(sequence.times) == 0 {
		return sequence.x + 18
	} else {

		first := sequence.times[0]
		last_index := len(sequence.times) - 1
		last := sequence.times[last_index]

		if value.Before(first) == true || value.Equal(first) == true {
			return sequence.x + 18
		} else if value.After(last) == true || value.Equal(last) == true {
			return sequence.x + sequence.width - 18
		} else {

			current_x := sequence.x + 18

			for index := 0; index < last_index; index = index + 1 {

				next := sequence.times[index+1]

				if (value.After(sequence.times[index]) == true || value.Equal(sequence.times[index]) == true) && (value.Before(next) == true || value.Equal(next) == true) {

					interval := next.Sub(sequence.times[index]).Seconds()
					fraction := 0.0

					if interval > 0 {
						fraction = value.Sub(sequence.times[index]).Seconds() / interval
					}

					width := 0.0

					if index < len(sequence.interval_widths) {
						width = sequence.interval_widths[index]
					}

					return current_x + fraction*width

				}

				if index < len(sequence.interval_widths) {
					current_x = current_x + sequence.interval_widths[index]
				}

			}

			return sequence.x + sequence.width - 18

		}

	}

}

func (timeline *AgentTimeline) positionForTime(sequences []timelineSequence, value time.Time) float64 {

	if len(sequences) == 0 {
		return 0
	} else {

		for index := range sequences {

			sequence := &sequences[index]

			if value.Before(sequence.start) == false && value.After(sequence.end) == false {
				return timeline.positionInSequence(sequence, value)
			}

		}

		if value.Before(sequences[0].start) == true {
			return sequences[0].x + 18
		} else if value.After(sequences[len(sequences)-1].end) == true {

			last := &sequences[len(sequences)-1]
			return last.x + last.width - 18

		} else {

			for index := 0; index+1 < len(sequences); index = index + 1 {

				if value.After(sequences[index].end) == true && value.Before(sequences[index+1].start) == true {
					return sequences[index].x + sequences[index].width - 18
				}

			}

			return sequences[0].x + 18

		}

	}

}

func (timeline *AgentTimeline) formatGap(gap time.Duration) string {

	seconds := int(gap.Seconds())

	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	} else if seconds < 3600 {
		return fmt.Sprintf("%dm %ds", seconds/60, seconds%60)
	} else {
		return fmt.Sprintf("%dh %dm", seconds/3600, (seconds%3600)/60)
	}

}

func (timeline *AgentTimeline) sequenceLabel(sequence timelineSequence) string {

	if sequence.reason == "prompt" {
		return "Prompt"
	} else if sequence.reason == "tool_round" {
		return "Tool round"
	} else if sequence.reason == "gap" {
		return "After idle"
	} else {
		return "Start"
	}

}

func (timeline *AgentTimeline) ensure() {

	if timeline.initialized == true {
		return
	}

	if timeline.Component == nil || timeline.Component.Element == nil {
		return
	}

	html := "<div class=\"timeline-scroll\" data-name=\"timeline-scroll\">"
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
	html += "<div class=\"timeline-canvas\"></div>"
	html += "</div>"

	timeline.Component.Element.SetInnerHTML(html)
	timeline.scroll = timeline.Component.Element.QuerySelector("div[data-name=\"timeline-scroll\"]")
	timeline.canvas = timeline.Component.Element.QuerySelector("div.timeline-canvas")
	timeline.initialized = true

}

func (timeline *AgentTimeline) updateCanvas(html string) {

	if timeline.canvas == nil || timeline.last_markup == html {
		return
	}

	scroll_left := 0.0
	scroll_top := 0.0

	if timeline.scroll != nil && timeline.scroll.Value != nil {

		scroll_left = timeline.scroll.Value.Get("scrollLeft").Float()
		scroll_top = timeline.scroll.Value.Get("scrollTop").Float()

	}

	timeline.canvas.SetInnerHTML(html)
	timeline.last_markup = html

	if timeline.scroll != nil && timeline.scroll.Value != nil {

		timeline.scroll.Value.Set("scrollLeft", scroll_left)
		timeline.scroll.Value.Set("scrollTop", scroll_top)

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

		timeline.ensure()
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

		timeline.ensure()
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

			timeline.updateCanvas("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return timeline.Component.Element

		}

		events := timeline.collectEvents(agents)
		sequences := timeline.partitionEvents(events)
		width := timeline.layoutSequences(sequences)
		now := timeline.now()
		lane_height := 76.0
		top_margin := 54.0
		bottom_margin := 16.0
		height := top_margin + float64(len(agents))*lane_height + bottom_margin
		spawn_links := make([]string, 0)
		date_prefix := false

		if len(sequences) > 0 && sequences[len(sequences)-1].end.Sub(sequences[0].start) > 24*time.Hour {
			date_prefix = true
		}

		html := "<svg class=\"timeline-svg\" width=\"" + fmt.Sprintf("%.0f", width) + "\" height=\"" + fmt.Sprintf("%.0f", height) + "\" viewBox=\"0 0 " + fmt.Sprintf("%.0f", width) + " " + fmt.Sprintf("%.0f", height) + "\" role=\"img\" aria-label=\"Agent work timeline\">"

		for index, sequence := range sequences {

			timestamp := sequence.start.Format("15:04:05")

			if date_prefix == true {
				timestamp = sequence.start.Format("01-02 15:04")
			}

			if sequence.gap_width > 0 {

				center_x := sequence.gap_x + sequence.gap_width/2
				html += "<rect class=\"timeline-gap\" x=\"" + fmt.Sprintf("%.2f", sequence.gap_x) + "\" y=\"40\" width=\"" + fmt.Sprintf("%.2f", sequence.gap_width) + "\" height=\"" + fmt.Sprintf("%.2f", height-40-bottom_margin) + "\"/>"
				html += "<line class=\"timeline-gap-edge\" x1=\"" + fmt.Sprintf("%.2f", sequence.gap_x) + "\" y1=\"40\" x2=\"" + fmt.Sprintf("%.2f", sequence.gap_x) + "\" y2=\"" + fmt.Sprintf("%.2f", height-bottom_margin) + "\"/>"
				html += "<line class=\"timeline-gap-edge\" x1=\"" + fmt.Sprintf("%.2f", sequence.gap_x+sequence.gap_width) + "\" y1=\"40\" x2=\"" + fmt.Sprintf("%.2f", sequence.gap_x+sequence.gap_width) + "\" y2=\"" + fmt.Sprintf("%.2f", height-bottom_margin) + "\"/>"
				html += "<text class=\"timeline-gap-label\" x=\"" + fmt.Sprintf("%.2f", center_x) + "\" y=\"24\" text-anchor=\"middle\">+" + utils_fmt.SanitizeContent(timeline.formatGap(sequence.gap_before)) + "</text>"

			}

			html += "<rect class=\"timeline-sequence-bg\" data-index=\"" + strconv.Itoa(index) + "\" x=\"" + fmt.Sprintf("%.2f", sequence.x) + "\" y=\"40\" width=\"" + fmt.Sprintf("%.2f", sequence.width) + "\" height=\"" + fmt.Sprintf("%.2f", height-40-bottom_margin) + "\"/>"
			html += "<line class=\"timeline-sequence-marker\" x1=\"" + fmt.Sprintf("%.2f", sequence.x) + "\" y1=\"40\" x2=\"" + fmt.Sprintf("%.2f", sequence.x) + "\" y2=\"" + fmt.Sprintf("%.2f", height-bottom_margin) + "\"/>"
			html += "<text class=\"timeline-tick\" x=\"" + fmt.Sprintf("%.2f", sequence.x+4) + "\" y=\"16\">" + utils_fmt.SanitizeContent(timestamp) + "</text>"
			html += "<text class=\"timeline-sequence-label\" x=\"" + fmt.Sprintf("%.2f", sequence.x+4) + "\" y=\"32\">" + utils_fmt.SanitizeContent(timeline.sequenceLabel(sequence)) + "</text>"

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
				start_time = sequences[0].start
			}

			end_time := agent.FinishedAt.Time

			if end_time.IsZero() == true || agent.Status == "working" || agent.Status == "planning" {
				end_time = now
			}

			if end_time.Before(start_time) == true {
				end_time = start_time
			}

			x_start := timeline.positionForTime(sequences, start_time)
			x_end := timeline.positionForTime(sequences, end_time)
			bar_width := x_end - x_start

			if bar_width < 8 {
				bar_width = 8
			}

			bar_hit_width := bar_width

			if bar_hit_width < 18 {
				bar_hit_width = 18
			}

			bar_hit_x := x_start + (bar_width-bar_hit_width)/2

			html += "<g class=\"agent-lane\" data-status=\"" + utils_fmt.SanitizeContent(status) + "\">"
			html += "<rect class=\"timeline-lane-bg\" x=\"0\" y=\"" + fmt.Sprintf("%.2f", lane_y) + "\" width=\"" + fmt.Sprintf("%.0f", width) + "\" height=\"" + fmt.Sprintf("%.0f", lane_height) + "\"/>"
			html += "<text class=\"timeline-agent-name\" x=\"12\" y=\"" + fmt.Sprintf("%.2f", lane_y+25) + "\">" + utils_fmt.SanitizeContent(agent.Name) + "</text>"
			html += "<text class=\"timeline-agent-detail\" x=\"12\" y=\"" + fmt.Sprintf("%.2f", lane_y+43) + "\">" + utils_fmt.SanitizeContent(agent.Role+" · "+status) + "</text>"
			html += "<rect class=\"agent-bar\" x=\"" + fmt.Sprintf("%.2f", x_start) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+61) + "\" width=\"" + fmt.Sprintf("%.2f", bar_width) + "\" height=\"6\" rx=\"2\"/>"
			html += "<rect class=\"timeline-hit\" data-hit=\"agent\" data-key=\"" + utils_fmt.SanitizeContent(agent.Name+"|agent") + "\" x=\"" + fmt.Sprintf("%.2f", bar_hit_x) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+54) + "\" width=\"" + fmt.Sprintf("%.2f", bar_hit_width) + "\" height=\"18\"/>"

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

			groups := make(map[time.Time][]int)

			for message_index, message := range agent.Messages {

				if message != nil && message.Created.IsZero() == false {

					created := message.Created.Time
					groups[created] = append(groups[created], message_index)

				}

			}

			group_times := make([]time.Time, 0, len(groups))

			for created := range groups {
				group_times = append(group_times, created)
			}

			sort.SliceStable(group_times, func(a int, b int) bool {
				return group_times[a].Before(group_times[b])
			})

			for _, created := range group_times {

				message_indexes := groups[created]
				x := timeline.positionForTime(sequences, created)
				first_message := agent.Messages[message_indexes[0]]
				role := first_message.Role

				if role == "" {
					role = "assistant"
				}

				key := ""
				has_reasoning := false

				if len(message_indexes) == 1 {
					key = agent.Name + "|message|" + strconv.Itoa(message_indexes[0])
				} else {

					index_parts := make([]string, 0, len(message_indexes))

					for _, message_index := range message_indexes {
						index_parts = append(index_parts, strconv.Itoa(message_index))
					}

					key = agent.Name + "|messages|" + strings.Join(index_parts, ",")

				}

				for _, message_index := range message_indexes {

					message := agent.Messages[message_index]

					if message != nil && message.ReasoningContent != "" {
						has_reasoning = true
					}

				}

				html += "<rect class=\"timeline-message\" data-role=\"" + utils_fmt.SanitizeContent(role) + "\" x=\"" + fmt.Sprintf("%.2f", x-2) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+12) + "\" width=\"4\" height=\"16\"/>"

				if has_reasoning == true {
					html += "<rect class=\"timeline-message\" data-role=\"reasoning\" x=\"" + fmt.Sprintf("%.2f", x+4) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+14) + "\" width=\"2\" height=\"12\"/>"
				}

				if len(message_indexes) > 1 {
					html += "<text class=\"timeline-count\" x=\"" + fmt.Sprintf("%.2f", x+8) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+23) + "\">×" + strconv.Itoa(len(message_indexes)) + "</text>"
				}

				html += "<rect class=\"timeline-hit\" data-hit=\"message\" data-role=\"" + utils_fmt.SanitizeContent(role) + "\" data-key=\"" + utils_fmt.SanitizeContent(key) + "\" x=\"" + fmt.Sprintf("%.2f", x-9) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+6) + "\" width=\"18\" height=\"28\"/>"

				for _, message_index := range message_indexes {

					message := agent.Messages[message_index]

					if message != nil && message.Role == "assistant" && len(message.ToolCalls) > 0 {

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

							call_x_start := timeline.positionForTime(sequences, cursor)
							call_x_end := timeline.positionForTime(sequences, call_end)
							visual_width := call_x_end - call_x_start

							if visual_width < 8 {
								visual_width = 8
							}

							hit_width := visual_width

							if hit_width < 18 {
								hit_width = 18
							}

							hit_x := call_x_start + (visual_width-hit_width)/2
							call_key := agent.Name + "|tool|" + strconv.Itoa(message_index) + "|" + strconv.Itoa(tool_index)

							html += "<rect class=\"timeline-tool-call\" data-kind=\"" + call_kind + "\" x=\"" + fmt.Sprintf("%.2f", call_x_start) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+40) + "\" width=\"" + fmt.Sprintf("%.2f", visual_width) + "\" height=\"10\" rx=\"2\"/>"
							html += "<rect class=\"timeline-hit\" data-hit=\"tool\" data-kind=\"" + call_kind + "\" data-key=\"" + utils_fmt.SanitizeContent(call_key) + "\" x=\"" + fmt.Sprintf("%.2f", hit_x) + "\" y=\"" + fmt.Sprintf("%.2f", lane_y+34) + "\" width=\"" + fmt.Sprintf("%.2f", hit_width) + "\" height=\"22\"/>"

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

												child_x := timeline.positionForTime(sequences, child_start)
												parent_x := call_x_start + visual_width/2
												parent_y := lane_y + 45
												child_y := top_margin + float64(child_index)*lane_height + 20
												mid_y := (parent_y + child_y) / 2

												spawn_links = append(spawn_links, "<path class=\"timeline-spawn-link\" d=\"M "+fmt.Sprintf("%.2f", parent_x)+" "+fmt.Sprintf("%.2f", parent_y)+" C "+fmt.Sprintf("%.2f", parent_x+30)+" "+fmt.Sprintf("%.2f", mid_y)+", "+fmt.Sprintf("%.2f", child_x-30)+" "+fmt.Sprintf("%.2f", mid_y)+", "+fmt.Sprintf("%.2f", child_x)+" "+fmt.Sprintf("%.2f", child_y)+"\"/>")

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

			}

			if agent.FinishedAt.IsZero() == false {

				finish_x := timeline.positionForTime(sequences, agent.FinishedAt.Time)
				html += "<line class=\"timeline-finish\" data-status=\"" + utils_fmt.SanitizeContent(status) + "\" x1=\"" + fmt.Sprintf("%.2f", finish_x) + "\" y1=\"" + fmt.Sprintf("%.2f", lane_y+8) + "\" x2=\"" + fmt.Sprintf("%.2f", finish_x) + "\" y2=\"" + fmt.Sprintf("%.2f", lane_y+68) + "\"/>"

			}

			html += "</g>"

		}

		for _, link := range spawn_links {
			html += link
		}

		html += "</svg>"
		timeline.updateCanvas(html)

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
