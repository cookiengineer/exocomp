//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type RequirementsSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Type        string                `json:"type"`
	State       string                `json:"state"`
	Collapsed   bool                  `json:"collapsed"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewRequirementsSidebar(placeholder string) *RequirementsSidebar {

	element := dom.GetDocument().CreateElement("requirements-sidebar")
	component := components.NewComponent(element)

	return &RequirementsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Type:        "all",
		State:       "all",
	}

}

func (sidebar *RequirementsSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search requirements ..."
	}

	types := [][2]string{
		{"all", "All"},
		{"func", "func"},
		{"interface", "interface"},
		{"struct", "struct"},
		{"type", "type"},
	}

	states := [][2]string{
		{"all", "All"},
		{"implemented", "Implemented"},
		{"unimplemented", "Unimplemented"},
	}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Type", "type", sidebar.Type, types)
	html += renderSidebarSelect("State", "state", sidebar.State, states)
	html += renderSidebarCollapse(sidebar.Collapsed)

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *RequirementsSidebar) SetCollapsed(is_collapsed bool) {

	sidebar.Collapsed = is_collapsed

	if sidebar.Component != nil && sidebar.Component.Element != nil {
		setCollapseButton(sidebar.Component.Element, is_collapsed)
	}

}

func (sidebar *RequirementsSidebar) Disable() bool {
	return false
}

func (sidebar *RequirementsSidebar) Enable() bool {
	return false
}

func (sidebar *RequirementsSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *RequirementsSidebar) Mount() bool {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return false
	} else {

		sidebar.Component.InitEvent("change-filter")
		sidebar.Component.InitEvent("toggle-collapse")
		sidebar.ensure()
		sidebar.events = newSidebarEvents(sidebar.Component)
		sidebar.events.Attach(sidebar.Component)

		return true

	}
}

func (sidebar *RequirementsSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *RequirementsSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()
		setCollapseButton(sidebar.Component.Element, sidebar.Collapsed)

		return sidebar.Component.Element

	}
}

func (sidebar *RequirementsSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<requirements-sidebar>" + sidebar.Component.Element.InnerHTML + "</requirements-sidebar>"

	}
}

func (sidebar *RequirementsSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
