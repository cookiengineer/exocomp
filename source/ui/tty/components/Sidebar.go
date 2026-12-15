package components

import "encoding/json"
import "exocomp/engine"
import "exocomp/tools/assets"
import "exocomp/tools/bugs"
import "exocomp/tools/changelog"
import "exocomp/tools/findings"
import "exocomp/types"
import "exocomp/ui/tty/styles"
import "exocomp/utils/chat/layout"
import sidebar_model "exocomp/utils/chat/sidebar"
import utils_tty "exocomp/utils/tty"
import "strings"
import "time"

const sidebarBreakpointColumns = 124

type sidebarLine struct {
	Text  string
	Style utils_tty.Style
}

type Sidebar struct {
	Session      *engine.Session
	Scroll       int
	forceVisible bool
	title        string
	empty        string
	lastRefresh  time.Time
	lines        []sidebarLine
}

func NewSidebar(session *engine.Session) *Sidebar {

	return &Sidebar{
		Session:      session,
		forceVisible: true,
		lines:        make([]sidebarLine, 0),
		lastRefresh:  time.Time{},
	}

}

func (sidebar *Sidebar) Toggle() {
	sidebar.forceVisible = (sidebar.forceVisible == false)
}

func (sidebar *Sidebar) IsVisible(width int) bool {

	model := layout.Compute(width, layout.TerminalMetrics(), true, sidebar.forceVisible)
	return model.ActivityVisible

}

func (sidebar *Sidebar) Width(available int) int {

	model := layout.Compute(available, layout.TerminalMetrics(), true, sidebar.forceVisible)
	return model.ActivityWidth

}

func (sidebar *Sidebar) Height(width int) int {
	return 0
}

func (sidebar *Sidebar) ScrollBy(delta int) {

	sidebar.Scroll += delta

	if sidebar.Scroll < 0 {
		sidebar.Scroll = 0
	}

}

func (sidebar *Sidebar) Refresh(now time.Time, is_force bool) {

	if is_force == false && now.Sub(sidebar.lastRefresh) < time.Second {
		return
	}

	sidebar.lastRefresh = now

	role := ""

	if sidebar.Session != nil && sidebar.Session.Agent != nil {
		role = sidebar.Session.Agent.Role
	}

	if sidebar.Session != nil && sidebar.Session.Config != nil && sidebar.Session.Config.Role != "" {
		role = sidebar.Session.Config.Role
	}

	profile := sidebar_model.ProfileForRole(role)
	entries := make([]sidebar_model.ActivityEntry, 0)

	if profile == sidebar_model.ProfilePentest {

		if tool := sidebar.Session.GetTool("assets"); tool != nil {

			if assets_tool, ok := tool.(*assets.Assets); ok == true {

				payload, err := json.Marshal(assets_tool)

				if err == nil {

					items := make([]types.Asset, 0)

					if json.Unmarshal(payload, &items) == nil {

						for _, asset := range items {

							title := asset.Value

							if title == "" {
								title = asset.URL
							}

							if title == "" {
								title = asset.Endpoint
							}

							endpoint := asset.Endpoint

							if endpoint == "" {
								endpoint = asset.URL
							}

							status := "untested"

							if asset.Tested == true {
								status = "tested"
							}

							entries = append(entries, sidebar_model.ActivityEntry{
								Kind:        "asset",
								AssetType:   string(asset.Type),
								Description: title,
								Title:       title,
								Endpoint:    endpoint,
								Status:      status,
							})

						}

					}

				}

			}

		}

		if tool := sidebar.Session.GetTool("findings"); tool != nil {

			if findings_tool, ok := tool.(*findings.Findings); ok == true {

				payload, err := json.Marshal(findings_tool)

				if err == nil {

					items := make([]types.FindingSummary, 0)

					if json.Unmarshal(payload, &items) == nil {

						for _, finding := range items {

							endpoint := finding.Endpoint

							if finding.Parameter != "" {
								endpoint += " ?" + finding.Parameter
							}

							entries = append(entries, sidebar_model.ActivityEntry{
								ID:          finding.ID,
								Kind:        "finding",
								Severity:    string(finding.Severity),
								Title:       finding.Title,
								Description: finding.Title,
								Endpoint:    endpoint,
								Status:      string(finding.Status),
							})

						}

					}

				}

			}

		}

	} else {

		if tool := sidebar.Session.GetTool("changelog"); tool != nil {

			if changelog_tool, ok := tool.(*changelog.Changelog); ok == true {

				items, err := changelog_tool.Snapshot()

				if err == nil {

					for _, entry := range items {
						entries = append(entries, sidebar_model.ActivityEntry{
							Kind:        "changelog",
							Date:        entry.Date,
							Type:        entry.Type,
							File:        entry.File,
							Symbol:      entry.Symbol,
							Description: entry.Description,
						})
					}

				}

			}

		}

		if tool := sidebar.Session.GetTool("bugs"); tool != nil {

			if bugs_tool, ok := tool.(*bugs.Bugs); ok == true {

				items, err := bugs_tool.Snapshot()

				if err == nil {

					for _, bug := range items {
						entries = append(entries, sidebar_model.ActivityEntry{
							Kind:        "bug",
							File:        bug.File,
							Symbol:      bug.Symbol,
							Description: bug.Description,
							Fixed:       bug.IsFixed,
						})
					}

				}

			}

		}

	}

	title := "Session"

	if sidebar.Session != nil && sidebar.Session.Agent != nil && strings.TrimSpace(sidebar.Session.Agent.Name) != "" {
		title = sidebar.Session.Agent.Name
	}

	model := sidebar_model.BuildProfile(title, profile, entries)
	sidebar.title = model.Title
	sidebar.empty = model.Empty
	lines := make([]sidebarLine, 0)
	width := max(20, sidebar.Width(120)-2)

	for _, section := range model.Sections {

		lines = append(lines, sidebarLine{Text: section.Heading, Style: styles.SidebarSection})

		for _, entry := range section.Entries {

			style := styles.SidebarText

			if entry.Tone == sidebar_model.ToneError {
				style = styles.SidebarPanelError
			}

			for _, line := range utils_tty.Wrap(entry.Title, width) {
				lines = append(lines, sidebarLine{Text: line, Style: style})
			}

			for _, line := range utils_tty.Wrap(entry.Detail, width) {
				lines = append(lines, sidebarLine{Text: "  " + line, Style: styles.SidebarMuted})
			}

			if section.Spaced == true {
				lines = append(lines, sidebarLine{Text: "", Style: styles.SidebarPanel})
			}

		}

	}

	sidebar.lines = lines

}

func (sidebar *Sidebar) Render(buffer *utils_tty.Buffer, rect utils_tty.Rect, elapsed time.Duration) {

	if rect.Width <= 0 || rect.Height <= 0 {
		return
	}

	buffer.Fill(rect, ' ', styles.SidebarPanel)

	content_x := rect.X + 2
	content_width := max(1, rect.Width-5)
	content_y := rect.Y + 1

	title := sidebar.title

	if title == "" {
		title = "Session"
	}

	if rect.Height >= 5 {

		buffer.WriteString(content_x, rect.Y+1, utils_tty.Truncate(title, max(0, rect.Width-4)), styles.SidebarTitle)
		content_y = rect.Y + 3

	}

	content_height := max(0, rect.Y+rect.Height-1-content_y)

	if len(sidebar.lines) == 0 {

		if content_height > 0 {

			message := sidebar.empty

			if message == "" {
				message = "No changelog or open bugs yet."
			}

			buffer.WriteString(content_x, content_y, utils_tty.Truncate(message, content_width), styles.SidebarMuted)

		}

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
