//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type AssetsSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Type        string                `json:"type"`
	Scope       string                `json:"scope"`
	Tested      string                `json:"tested"`
	Confidence  string                `json:"confidence"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewAssetsSidebar(placeholder string) *AssetsSidebar {

	element := dom.GetDocument().CreateElement("assets-sidebar")
	component := components.NewComponent(element)

	return &AssetsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Type:        "all",
		Scope:       "all",
		Tested:      "all",
		Confidence:  "all",
	}

}

func (sidebar *AssetsSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search assets ..."
	}

	types := [][2]string{
		{"all", "All"},
		{"ip", "ip"},
		{"cidr", "cidr"},
		{"domain", "domain"},
		{"subdomain", "subdomain"},
		{"url", "url"},
		{"endpoint", "endpoint"},
		{"port", "port"},
		{"service", "service"},
		{"technology", "technology"},
		{"dns_record", "dns_record"},
		{"certificate", "certificate"},
		{"cloud_asset", "cloud_asset"},
		{"credential", "credential"},
	}

	scope := [][2]string{{"all", "All"}, {"in", "In scope"}, {"out", "Out of scope"}}
	tested := [][2]string{{"all", "All"}, {"tested", "Tested"}, {"untested", "Untested"}}
	confidence := [][2]string{{"all", "All"}, {"observed", "Observed"}, {"inferred", "Inferred"}, {"unverified", "Unverified"}}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Type", "type", sidebar.Type, types)
	html += renderSidebarSelect("Scope", "scope", sidebar.Scope, scope)
	html += renderSidebarSelect("Tested", "tested", sidebar.Tested, tested)
	html += renderSidebarSelect("Confidence", "confidence", sidebar.Confidence, confidence)

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *AssetsSidebar) Disable() bool {
	return false
}

func (sidebar *AssetsSidebar) Enable() bool {
	return false
}

func (sidebar *AssetsSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *AssetsSidebar) Mount() bool {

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

func (sidebar *AssetsSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *AssetsSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()

		return sidebar.Component.Element

	}
}

func (sidebar *AssetsSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<assets-sidebar>" + sidebar.Component.Element.InnerHTML + "</assets-sidebar>"

	}
}

func (sidebar *AssetsSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
