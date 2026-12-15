//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type AgentsSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Status      string                `json:"status"`
	Zoom        string                `json:"zoom"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewAgentsSidebar(placeholder string) *AgentsSidebar {

	element := dom.GetDocument().CreateElement("agents-sidebar")
	component := components.NewComponent(element)

	return &AgentsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Status:      "all",
		Zoom:        "fit",
	}

}

func (sidebar *AgentsSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search agents ..."
	}

	statuses := [][2]string{
		{"all", "All"},
		{"planning", "Planning"},
		{"working", "Working"},
		{"finished", "Finished"},
		{"failed", "Failed"},
		{"fired", "Fired"},
	}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Status", "status", sidebar.Status, statuses)
	html += renderSidebarSelect("Zoom", "zoom", sidebar.Zoom, [][2]string{{"fit", "Fit"}, {"2", "2×"}, {"4", "4×"}, {"8", "8×"}})

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *AgentsSidebar) Disable() bool {
	return false
}

func (sidebar *AgentsSidebar) Enable() bool {
	return false
}

func (sidebar *AgentsSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *AgentsSidebar) Mount() bool {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return false
	} else {

		sidebar.Component.InitEvent("change-filter")
		sidebar.ensure()
		sidebar.events = newSidebarEvents(sidebar.Component)
		sidebar.events.Attach(sidebar.Component)

		return true

	}
}

func (sidebar *AgentsSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *AgentsSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()

		return sidebar.Component.Element

	}
}

func (sidebar *AgentsSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<agents-sidebar>" + sidebar.Component.Element.InnerHTML + "</agents-sidebar>"

	}
}

func (sidebar *AgentsSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
