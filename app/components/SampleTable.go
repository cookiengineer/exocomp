//go:build wasm

package components

import app_types "exocomp-app/types"
import utils_fmt "exocomp-app/utils/fmt"
import "fmt"
import "strconv"
import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type SampleTable struct {
	Component   *components.Component      `json:"component"`
	samples     []*app_types.SampleSummary `json:"-"`
	empty       string                     `json:"-"`
	initialized bool                       `json:"-"`
	events      *tableEvents               `json:"-"`
}

func NewSampleTable() *SampleTable {

	element := dom.GetDocument().CreateElement("sample-table")
	component := components.NewComponent(element)

	return &SampleTable{
		Component: &component,
		samples:   make([]*app_types.SampleSummary, 0),
	}

}

func (table *SampleTable) SetSamples(samples []*app_types.SampleSummary) {

	table.samples = samples
	table.Render()

}

func (table *SampleTable) Disable() bool {
	return false
}

func (table *SampleTable) Enable() bool {
	return false
}

func (table *SampleTable) SetScheduler(scheduler interfaces.Scheduler) {

	if table.Component != nil {
		table.Component.SetScheduler(scheduler)
	}

}

func (table *SampleTable) Mount() bool {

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

func (table *SampleTable) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && table.Component != nil && table.Component.Element != nil {

		if utils.MatchesQuery(table.Component.Element, selectors[0]) == true {
			return table
		}

	}

	return nil

}

func (table *SampleTable) Render() *dom.Element {

	if table.Component == nil || table.Component.Element == nil {
		return nil
	} else {

		if len(table.samples) == 0 {

			empty := table.empty

			if empty == "" {
				empty = "No samples recorded yet."
			}

			table.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return table.Component.Element

		}

		html := "<div class=\"table-scroll\"><table><thead><tr>"
		html += "<th>Filename</th><th>Format</th><th>Family</th><th>Classification</th><th>Size</th><th>Artifacts</th><th>Behaviors</th><th>IOCs</th><th>TTPs</th><th>Detections</th><th>Tags</th><th>Updated</th>"
		html += "</tr></thead><tbody>"

		for index, sample := range table.samples {

			if sample == nil {
				continue
			}

			updated := ""

			if sample.UpdatedAt.IsZero() == false {
				updated = sample.UpdatedAt.Format("2006-01-02 15:04:05")
			}

			html += "<tr data-key=\"" + strconv.Itoa(index) + "\" data-format=\"" + utils_fmt.SanitizeContent(sample.Format) + "\">"
			html += "<td><span data-role=\"sample-filename\">" + utils_fmt.SanitizeContent(sample.Filename) + "</span></td>"
			html += "<td><span data-role=\"sample-format\">" + utils_fmt.SanitizeContent(sample.Format) + "</span></td>"
			html += "<td>" + utils_fmt.SanitizeContent(sample.Family) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(sample.Classification) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(fmt.Sprintf("%d B", sample.Size)) + "</td>"
			html += "<td>" + strconv.Itoa(sample.ArtifactCount) + "</td>"
			html += "<td>" + strconv.Itoa(sample.BehaviorCount) + "</td>"
			html += "<td>" + strconv.Itoa(sample.IOCCount) + "</td>"
			html += "<td>" + strconv.Itoa(sample.TTPCount) + "</td>"
			html += "<td>" + strconv.Itoa(sample.DetectionCount) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(strings.Join(sample.Tags, ", ")) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(updated) + "</td>"
			html += "</tr>"

		}

		html += "</tbody></table></div>"
		table.Component.Element.SetInnerHTML(html)

		return table.Component.Element

	}
}

func (table *SampleTable) String() string {

	if table.Component == nil || table.Component.Element == nil {
		return ""
	} else {

		return "<sample-table>" + table.Component.Element.InnerHTML + "</sample-table>"

	}
}

func (table *SampleTable) Unmount() bool {

	if table.events != nil {

		table.events.Detach(table.Component)
		table.events = nil

	}

	return true

}
