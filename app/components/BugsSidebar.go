//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type BugsSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Status      string                `json:"status"`
	Collapsed   bool                  `json:"collapsed"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewBugsSidebar(placeholder string) *BugsSidebar {

	element := dom.GetDocument().CreateElement("bugs-sidebar")
	component := components.NewComponent(element)

	return &BugsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Status:      "all",
	}

}

func (sidebar *BugsSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search bugs ..."
	}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Status", "status", sidebar.Status, [][2]string{{"all", "All"}, {"open", "Open"}, {"fixed", "Fixed"}})
	html += renderSidebarCollapse(sidebar.Collapsed)

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *BugsSidebar) SetCollapsed(is_collapsed bool) {

	sidebar.Collapsed = is_collapsed

	if sidebar.Component != nil && sidebar.Component.Element != nil {
		setCollapseButton(sidebar.Component.Element, is_collapsed)
	}

}

func (sidebar *BugsSidebar) Disable() bool {
	return false
}

func (sidebar *BugsSidebar) Enable() bool {
	return false
}

func (sidebar *BugsSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *BugsSidebar) Mount() bool {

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

func (sidebar *BugsSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *BugsSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()
		setCollapseButton(sidebar.Component.Element, sidebar.Collapsed)

		return sidebar.Component.Element

	}
}

func (sidebar *BugsSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<bugs-sidebar>" + sidebar.Component.Element.InnerHTML + "</bugs-sidebar>"

	}
}

func (sidebar *BugsSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
