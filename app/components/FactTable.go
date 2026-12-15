//go:build wasm

package components

import app_types "exocomp-app/types"
import utils_fmt "exocomp-app/utils/fmt"
import "strconv"
import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type FactTable struct {
	Component   *components.Component `json:"component"`
	facts       []*app_types.Fact     `json:"-"`
	empty       string                `json:"-"`
	initialized bool                  `json:"-"`
	events      *tableEvents          `json:"-"`
}

func NewFactTable() *FactTable {

	element := dom.GetDocument().CreateElement("fact-table")
	component := components.NewComponent(element)

	return &FactTable{
		Component: &component,
		facts:     make([]*app_types.Fact, 0),
	}

}

func (table *FactTable) SetFacts(facts []*app_types.Fact) {

	table.facts = facts
	table.Render()

}

func (table *FactTable) Disable() bool {
	return false
}

func (table *FactTable) Enable() bool {
	return false
}

func (table *FactTable) SetScheduler(scheduler interfaces.Scheduler) {

	if table.Component != nil {
		table.Component.SetScheduler(scheduler)
	}

}

func (table *FactTable) Mount() bool {

	if table.Component == nil || table.Component.Element == nil {
		return false
	} else {

		empty := strings.TrimSpace(table.Component.Element.GetAttribute("data-empty"))

		if empty != "" {
			table.empty = empty
		}

		table.Component.InitEvent("select-record")
		table.events = newTableEvents(table.Component)
		table.events.Attach(table.Component)

		return true

	}
}

func (table *FactTable) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && table.Component != nil && table.Component.Element != nil {

		if utils.MatchesQuery(table.Component.Element, selectors[0]) == true {
			return table
		}

	}

	return nil

}

func (table *FactTable) Render() *dom.Element {

	if table.Component == nil || table.Component.Element == nil {
		return nil
	} else {

		if len(table.facts) == 0 {

			empty := table.empty

			if empty == "" {
				empty = "No facts recorded yet."
			}

			table.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return table.Component.Element

		}

		html := "<div class=\"table-scroll\"><table><thead><tr>"
		html += "<th>Summary</th><th>Kind</th><th>Confidence</th><th>Confirmed</th><th>Source</th><th>Tags</th><th>Updated</th>"
		html += "</tr></thead><tbody>"

		for index, fact := range table.facts {

			if fact == nil {
				continue
			}

			confirmed := "no"

			if fact.ConfirmedAt.IsZero() == false {

				confirmed = "yes"

				if fact.ConfirmedBy != "" {
					confirmed += " by " + fact.ConfirmedBy
				}

			}

			updated := ""

			if fact.UpdatedAt.IsZero() == false {
				updated = fact.UpdatedAt.Format("2006-01-02 15:04:05")
			}

			html += "<tr data-key=\"" + strconv.Itoa(index) + "\">"
			html += "<td>" + utils_fmt.SanitizeContent(fact.Summary) + "</td>"
			html += "<td><span data-role=\"fact-kind\">" + utils_fmt.SanitizeContent(fact.Kind) + "</span></td>"
			html += "<td>" + utils_fmt.SanitizeContent(fact.Confidence) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(confirmed) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(fact.Source) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(strings.Join(fact.Tags, ", ")) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(updated) + "</td>"
			html += "</tr>"

		}

		html += "</tbody></table></div>"
		table.Component.Element.SetInnerHTML(html)

		return table.Component.Element

	}
}

func (table *FactTable) String() string {

	if table.Component == nil || table.Component.Element == nil {
		return ""
	} else {

		return "<fact-table>" + table.Component.Element.InnerHTML + "</fact-table>"

	}
}

func (table *FactTable) Unmount() bool {

	if table.events != nil {

		table.events.Detach(table.Component)
		table.events = nil

	}

	return true

}
