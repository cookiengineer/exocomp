//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type FindingsSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Severity    string                `json:"severity"`
	Status      string                `json:"status"`
	Confidence  string                `json:"confidence"`
	Proof       string                `json:"proof"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewFindingsSidebar(placeholder string) *FindingsSidebar {

	element := dom.GetDocument().CreateElement("findings-sidebar")
	component := components.NewComponent(element)

	return &FindingsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Severity:    "all",
		Status:      "all",
		Confidence:  "all",
		Proof:       "all",
	}

}

func (sidebar *FindingsSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search findings ..."
	}

	severities := [][2]string{
		{"all", "All"},
		{"critical", "Critical"},
		{"high", "High"},
		{"medium", "Medium"},
		{"low", "Low"},
		{"info", "Info"},
	}

	statuses := [][2]string{
		{"all", "All"},
		{"candidate", "Candidate"},
		{"verified", "Verified"},
		{"fixed", "Fixed"},
		{"false_positive", "False positive"},
		{"accepted_risk", "Accepted risk"},
	}

	confidence := [][2]string{{"all", "All"}, {"observed", "Observed"}, {"inferred", "Inferred"}, {"unverified", "Unverified"}}
	proof := [][2]string{{"all", "All"}, {"executed_live", "Executed live"}, {"executed_lab", "Executed lab"}, {"static_unexecuted", "Static unexecuted"}}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Severity", "severity", sidebar.Severity, severities)
	html += renderSidebarSelect("Status", "status", sidebar.Status, statuses)
	html += renderSidebarSelect("Confidence", "confidence", sidebar.Confidence, confidence)
	html += renderSidebarSelect("Proof", "proof", sidebar.Proof, proof)

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *FindingsSidebar) Disable() bool {
	return false
}

func (sidebar *FindingsSidebar) Enable() bool {
	return false
}

func (sidebar *FindingsSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *FindingsSidebar) Mount() bool {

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

func (sidebar *FindingsSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *FindingsSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()

		return sidebar.Component.Element

	}
}

func (sidebar *FindingsSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<findings-sidebar>" + sidebar.Component.Element.InnerHTML + "</findings-sidebar>"

	}
}

func (sidebar *FindingsSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
