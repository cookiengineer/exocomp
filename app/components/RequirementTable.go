//go:build wasm

package components

import app_types "exocomp-app/types"
import utils_fmt "exocomp-app/utils/fmt"
import utils_path "exocomp-app/utils/path"
import "sort"
import "strconv"
import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type RequirementTable struct {
	Component    *components.Component    `json:"component"`
	Collapsed    bool                     `json:"collapsed"`
	requirements []*app_types.Requirement `json:"-"`
	empty        string                   `json:"-"`
	initialized  bool                     `json:"-"`
	events       *tableEvents             `json:"-"`
}

func NewRequirementTable() *RequirementTable {

	element := dom.GetDocument().CreateElement("requirement-table")
	component := components.NewComponent(element)

	return &RequirementTable{
		Component:    &component,
		requirements: make([]*app_types.Requirement, 0),
	}

}

func (table *RequirementTable) SetRequirements(requirements []*app_types.Requirement, is_collapsed bool) {

	table.requirements = requirements
	table.Collapsed = is_collapsed
	table.Render()

}

func (table *RequirementTable) Disable() bool {
	return false
}

func (table *RequirementTable) Enable() bool {
	return false
}

func (table *RequirementTable) SetScheduler(scheduler interfaces.Scheduler) {

	if table.Component != nil {
		table.Component.SetScheduler(scheduler)
	}

}

func (table *RequirementTable) Mount() bool {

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

func (table *RequirementTable) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && table.Component != nil && table.Component.Element != nil {

		if utils.MatchesQuery(table.Component.Element, selectors[0]) == true {
			return table
		}

	}

	return nil

}

func (table *RequirementTable) Render() *dom.Element {

	if table.Component == nil || table.Component.Element == nil {
		return nil
	} else {

		if len(table.requirements) == 0 {

			empty := table.empty

			if empty == "" {
				empty = "No requirements recorded yet."
			}

			table.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return table.Component.Element

		}

		grouped := make(map[string][]int)
		package_paths := make([]string, 0)

		for index, requirement := range table.requirements {

			if requirement == nil {
				continue
			}

			package_path := requirement.PackagePath()

			if table.Collapsed == true {
				package_path = utils_path.Collapse(package_path)
			}

			_, ok := grouped[package_path]

			if ok == false {

				grouped[package_path] = make([]int, 0)
				package_paths = append(package_paths, package_path)

			}

			grouped[package_path] = append(grouped[package_path], index)

		}

		sort.Strings(package_paths)

		html := "<div class=\"table-scroll\"><table><thead><tr>"
		html += "<th>Type</th><th>File</th><th>Symbol</th><th>Declaration</th><th>Behavior</th><th>Implemented</th>"
		html += "</tr></thead>"

		for _, package_path := range package_paths {

			label := package_path

			if label == "" {
				label = "."
			}

			html += "<tbody data-package=\"" + utils_fmt.SanitizeContent(package_path) + "\">"
			html += "<tr class=\"package-row\"><td colspan=\"6\">" + utils_fmt.SanitizeContent(label) + "</td></tr>"

			for _, index := range grouped[package_path] {

				requirement := table.requirements[index]

				state := "unimplemented"
				state_tone := "warning"

				if requirement.IsImplemented == true {

					state = "implemented"
					state_tone = "success"

				}

				html += "<tr data-key=\"" + strconv.Itoa(index) + "\" data-state=\"" + state + "\">"
				html += "<td>" + utils_fmt.SanitizeContent(requirement.Type) + "</td>"
				html += "<td>" + utils_fmt.SanitizeContent(strings.TrimPrefix(requirement.File, "./")) + "</td>"
				html += "<td>" + utils_fmt.SanitizeContent(requirement.Symbol) + "</td>"
				html += "<td><code>" + utils_fmt.SanitizeContent(requirement.Declaration) + "</code></td>"
				html += "<td>" + utils_fmt.SanitizeContent(requirement.Behavior) + "</td>"
				html += "<td><span data-role=\"state\" data-tone=\"" + state_tone + "\">" + state + "</span></td>"
				html += "</tr>"

			}

			html += "</tbody>"

		}

		html += "</table></div>"
		table.Component.Element.SetInnerHTML(html)

		return table.Component.Element

	}
}

func (table *RequirementTable) String() string {

	if table.Component == nil || table.Component.Element == nil {
		return ""
	} else {

		return "<requirement-table>" + table.Component.Element.InnerHTML + "</requirement-table>"

	}
}

func (table *RequirementTable) Unmount() bool {

	if table.events != nil {

		table.events.Detach(table.Component)
		table.events = nil

	}

	return true

}
