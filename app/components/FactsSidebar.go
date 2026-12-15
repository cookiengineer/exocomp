//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type FactsSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Kind        string                `json:"kind"`
	Confidence  string                `json:"confidence"`
	Confirmed   string                `json:"confirmed"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewFactsSidebar(placeholder string) *FactsSidebar {

	element := dom.GetDocument().CreateElement("facts-sidebar")
	component := components.NewComponent(element)

	return &FactsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Kind:        "all",
		Confidence:  "all",
		Confirmed:   "all",
	}

}

func (sidebar *FactsSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search facts ..."
	}

	kinds := [][2]string{
		{"all", "All"},
		{"observation", "observation"},
		{"negative", "negative"},
		{"constraint", "constraint"},
		{"hypothesis", "hypothesis"},
		{"tooling", "tooling"},
		{"scope", "scope"},
	}

	confidence := [][2]string{{"all", "All"}, {"observed", "Observed"}, {"inferred", "Inferred"}, {"unverified", "Unverified"}}
	confirmed := [][2]string{{"all", "All"}, {"confirmed", "Confirmed"}, {"unconfirmed", "Unconfirmed"}}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Kind", "kind", sidebar.Kind, kinds)
	html += renderSidebarSelect("Confidence", "confidence", sidebar.Confidence, confidence)
	html += renderSidebarSelect("Confirmed", "confirmed", sidebar.Confirmed, confirmed)

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *FactsSidebar) Disable() bool {
	return false
}

func (sidebar *FactsSidebar) Enable() bool {
	return false
}

func (sidebar *FactsSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *FactsSidebar) Mount() bool {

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

func (sidebar *FactsSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *FactsSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()

		return sidebar.Component.Element

	}
}

func (sidebar *FactsSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<facts-sidebar>" + sidebar.Component.Element.InnerHTML + "</facts-sidebar>"

	}
}

func (sidebar *FactsSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
