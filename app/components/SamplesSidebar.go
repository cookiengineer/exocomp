//go:build wasm

package components

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type SamplesSidebar struct {
	Component   *components.Component `json:"component"`
	Placeholder string                `json:"placeholder"`
	Search      string                `json:"query"`
	Format      string                `json:"format"`
	initialized bool                  `json:"-"`
	events      *sidebarEvents        `json:"-"`
}

func NewSamplesSidebar(placeholder string) *SamplesSidebar {

	element := dom.GetDocument().CreateElement("samples-sidebar")
	component := components.NewComponent(element)

	return &SamplesSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Format:      "all",
	}

}

func (sidebar *SamplesSidebar) ensure() {

	if sidebar.initialized == true {
		return
	}

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return
	}

	placeholder := strings.TrimSpace(sidebar.Placeholder)

	if placeholder == "" {
		placeholder = "Search samples ..."
	}

	formats := [][2]string{
		{"all", "All"},
		{"pe", "PE"},
		{"elf", "ELF"},
		{"macho", "Mach-O"},
		{"zip", "ZIP"},
		{"gzip", "GZip"},
		{"pdf", "PDF"},
		{"text", "Text"},
		{"unknown", "Unknown"},
	}

	html := "<div class=\"filter-title\">Filter</div>"
	html += renderSidebarSearch("Search", placeholder, sidebar.Search)
	html += renderSidebarSelect("Format", "format", sidebar.Format, formats)

	sidebar.Component.Element.SetInnerHTML(html)
	sidebar.initialized = true

}

func (sidebar *SamplesSidebar) Disable() bool {
	return false
}

func (sidebar *SamplesSidebar) Enable() bool {
	return false
}

func (sidebar *SamplesSidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *SamplesSidebar) Mount() bool {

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

func (sidebar *SamplesSidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil {

		if utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
			return sidebar
		}

	}

	return nil

}

func (sidebar *SamplesSidebar) Render() *dom.Element {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return nil
	} else {

		sidebar.ensure()

		return sidebar.Component.Element

	}
}

func (sidebar *SamplesSidebar) String() string {

	if sidebar.Component == nil || sidebar.Component.Element == nil {
		return ""
	} else {

		return "<samples-sidebar>" + sidebar.Component.Element.InnerHTML + "</samples-sidebar>"

	}

}

func (sidebar *SamplesSidebar) Unmount() bool {

	if sidebar.events != nil {

		sidebar.events.Detach(sidebar.Component)
		sidebar.events = nil

	}

	return true

}
