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

type FindingTable struct {
	Component   *components.Component       `json:"component"`
	findings    []*app_types.FindingSummary `json:"-"`
	empty       string                      `json:"-"`
	initialized bool                        `json:"-"`
	events      *tableEvents                `json:"-"`
}

func NewFindingTable() *FindingTable {

	element := dom.GetDocument().CreateElement("finding-table")
	component := components.NewComponent(element)

	return &FindingTable{
		Component: &component,
		findings:  make([]*app_types.FindingSummary, 0),
	}

}

func (table *FindingTable) SetFindings(findings []*app_types.FindingSummary) {

	table.findings = findings
	table.Render()

}

func (table *FindingTable) Disable() bool {
	return false
}

func (table *FindingTable) Enable() bool {
	return false
}

func (table *FindingTable) SetScheduler(scheduler interfaces.Scheduler) {

	if table.Component != nil {
		table.Component.SetScheduler(scheduler)
	}

}

func (table *FindingTable) Mount() bool {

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

func (table *FindingTable) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && table.Component != nil && table.Component.Element != nil {

		if utils.MatchesQuery(table.Component.Element, selectors[0]) == true {
			return table
		}

	}

	return nil

}

func (table *FindingTable) Render() *dom.Element {

	if table.Component == nil || table.Component.Element == nil {
		return nil
	} else {

		if len(table.findings) == 0 {

			empty := table.empty

			if empty == "" {
				empty = "No findings recorded yet."
			}

			table.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return table.Component.Element

		}

		html := "<div class=\"table-scroll\"><table><thead><tr>"
		html += "<th>Severity</th><th>CVSS</th><th>Title</th><th>Status</th><th>Confidence</th><th>Proof</th><th>Class</th><th>Endpoint</th><th>Parameter</th><th>Assets</th><th>Evidence</th><th>Updated</th>"
		html += "</tr></thead><tbody>"

		for index, finding := range table.findings {

			if finding == nil {
				continue
			}

			class := finding.VulnClass

			if finding.CWE != "" {

				if class != "" {
					class += " / " + finding.CWE
				} else {
					class = finding.CWE
				}

			}

			updated := ""

			if finding.UpdatedAt.IsZero() == false {
				updated = finding.UpdatedAt.Format("2006-01-02 15:04:05")
			}

			html += "<tr data-key=\"" + strconv.Itoa(index) + "\" data-severity=\"" + utils_fmt.SanitizeContent(finding.Severity) + "\">"
			html += "<td><span data-role=\"severity\" data-severity=\"" + utils_fmt.SanitizeContent(finding.Severity) + "\">" + utils_fmt.SanitizeContent(finding.Severity) + "</span></td>"
			html += "<td>" + utils_fmt.SanitizeContent(fmt.Sprintf("%.1f", finding.CVSS)) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(finding.Title) + "</td>"
			html += "<td><span data-role=\"finding-status\">" + utils_fmt.SanitizeContent(finding.Status) + "</span></td>"
			html += "<td>" + utils_fmt.SanitizeContent(finding.Confidence) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(finding.ProofBasis) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(class) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(finding.Endpoint) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(finding.Parameter) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(strings.Join(finding.AssetIDs, ", ")) + "</td>"
			html += "<td>" + strconv.Itoa(finding.EvidenceCount) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(updated) + "</td>"
			html += "</tr>"

		}

		html += "</tbody></table></div>"
		table.Component.Element.SetInnerHTML(html)

		return table.Component.Element

	}
}

func (table *FindingTable) String() string {

	if table.Component == nil || table.Component.Element == nil {
		return ""
	} else {

		return "<finding-table>" + table.Component.Element.InnerHTML + "</finding-table>"

	}
}

func (table *FindingTable) Unmount() bool {

	if table.events != nil {

		table.events.Detach(table.Component)
		table.events = nil

	}

	return true

}
