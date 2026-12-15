package components

import "exocomp/engine"
import "exocomp/ui/tty/styles"
import "exocomp/utils/chat/layout"
import sidebar_model "exocomp/utils/chat/sidebar"
import utils_tty "exocomp/utils/tty"
import "time"

const agentSidebarBreakpointColumns = 100

type AgentSidebar struct {
	Session      *engine.Session
	Selected     string
	Scroll       int
	forceVisible bool
	title        string
	lastRefresh  time.Time
	lines        []sidebarLine
}

func NewAgentSidebar(session *engine.Session) *AgentSidebar {

	return &AgentSidebar{
		Session:      session,
		forceVisible: true,
		lines:        make([]sidebarLine, 0),
		lastRefresh:  time.Time{},
	}

}

func (sidebar *AgentSidebar) Toggle() {
	sidebar.forceVisible = (sidebar.forceVisible == false)
}

func (sidebar *AgentSidebar) IsVisible(width int) bool {

	model := layout.Compute(width, layout.TerminalMetrics(), sidebar.forceVisible, true)
	return model.AgentVisible

}

func (sidebar *AgentSidebar) Width(available int) int {

	model := layout.Compute(available, layout.TerminalMetrics(), sidebar.forceVisible, true)
	return model.AgentWidth

}

func (sidebar *AgentSidebar) Height(width int) int {
	return 0
}

func (sidebar *AgentSidebar) ScrollBy(delta int) {

	sidebar.Scroll += delta

	if sidebar.Scroll < 0 {
		sidebar.Scroll = 0
	}

}

func (sidebar *AgentSidebar) Refresh(now time.Time, is_force bool) {

	if is_force == false && now.Sub(sidebar.lastRefresh) < time.Second {
		return
	}

	sidebar.lastRefresh = now

	agents := make([]sidebar_model.Agent, 0)

	if sidebar.Session != nil {

		for _, agent := range sidebar.Session.GetAgents() {

			active := false
			waiting := false

			if sidebar.Session.Agent != nil && agent.Name == sidebar.Session.Agent.Name {

				active = true
				waiting = sidebar.Session.IsWaiting()

			}

			agents = append(agents, sidebar_model.Agent{
				Name:    agent.Name,
				Role:    agent.Role,
				Status:  agent.Status,
				Active:  active,
				Waiting: waiting,
			})

		}

	}

	model := sidebar_model.BuildAgents(agents, sidebar.Selected)
	sidebar.title = model.Title
	lines := make([]sidebarLine, 0)

	for _, section := range model.Sections {

		if section.Heading != "" {
			lines = append(lines, sidebarLine{Text: section.Heading, Style: styles.SidebarSection})
		}

		for _, entry := range section.Entries {

			prefix := "  "

			if entry.Selected == true {
				prefix = "▸ "
			}

			style := styles.SidebarText

			if entry.Tone == sidebar_model.ToneSelected {
				style = styles.SidebarSelected
			}

			for _, line := range utils_tty.Wrap(prefix+entry.Title+" "+entry.Detail, max(20, sidebar.Width(120)-2)) {
				lines = append(lines, sidebarLine{Text: line, Style: style})
			}

		}

	}

	if len(lines) == 0 {
		lines = append(lines, sidebarLine{Text: model.Empty, Style: styles.SidebarMuted})
	}

	sidebar.lines = lines

}

func (sidebar *AgentSidebar) Render(buffer *utils_tty.Buffer, rect utils_tty.Rect, elapsed time.Duration) {

	if rect.Width <= 0 || rect.Height <= 0 {
		return
	}

	buffer.Fill(rect, ' ', styles.SidebarPanel)

	content_x := rect.X + 2
	content_width := max(1, rect.Width-4)
	content_y := rect.Y + 1

	if rect.Height >= 5 {

		title := sidebar.title

		if title == "" {
			title = "Agents"
		}

		buffer.WriteString(content_x, rect.Y+1, utils_tty.Truncate(title, max(0, rect.Width-4)), styles.SidebarTitle)
		content_y = rect.Y + 3

	}

	content_height := max(0, rect.Y+rect.Height-1-content_y)

	if len(sidebar.lines) == 0 {
		return
	}

	if sidebar.Scroll > len(sidebar.lines)-content_height {
		sidebar.Scroll = max(0, len(sidebar.lines)-content_height)
	}

	start := sidebar.Scroll

	for row := 0; row < content_height && start+row < len(sidebar.lines); row++ {

		line := sidebar.lines[start+row]
		text := utils_tty.PadRight(utils_tty.Truncate(line.Text, content_width), content_width)
		buffer.WriteString(content_x, content_y+row, text, line.Style)

	}

	drawSidebarScrollbar(
		buffer,
		rect.X+rect.Width-1,
		content_y,
		content_height,
		len(sidebar.lines),
		sidebar.Scroll,
	)

}
