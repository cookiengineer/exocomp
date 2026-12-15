//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type ChangelogSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Type        string                `json:"type"`
	Collapsed   bool                  `json:"collapsed"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewChangelogSidebar(placeholder string) *ChangelogSidebar {

	element := dom.GetDocument().CreateElement("changelog-sidebar")
	component := components.NewComponent(element)

	return &ChangelogSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Type:        "all",
	}

}

func (sidebar *ChangelogSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search changelog ..."
	}

	options := [][2]string{
		{"all", "All"},
		{"Add", "Add"},
		{"Change", "Change"},
		{"Deprecate", "Deprecate"},
		{"Fix", "Fix"},
		{"Remove", "Remove"},
	}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Type", "type", sidebar.Type, options)
	html += renderSidebarCollapse(sidebar.Collapsed)

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *ChangelogSidebar) SetCollapsed(is_collapsed bool) {

	sidebar.Collapsed = is_collapsed

	if sidebar.Component != nil && sidebar.Component.Element != nil {
		setCollapseButton(sidebar.Component.Element, is_collapsed)
	}

}

func (sidebar *ChangelogSidebar) Disable() bool {
	return false
}

func (sidebar *ChangelogSidebar) Enable() bool {
	return false
}

func (sidebar *ChangelogSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *ChangelogSidebar) Mount() bool {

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

func (sidebar *ChangelogSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *ChangelogSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()
		setCollapseButton(sidebar.Component.Element, sidebar.Collapsed)

		return sidebar.Component.Element

	}
}

func (sidebar *ChangelogSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<changelog-sidebar>" + sidebar.Component.Element.InnerHTML + "</changelog-sidebar>"

	}
}

func (sidebar *ChangelogSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
