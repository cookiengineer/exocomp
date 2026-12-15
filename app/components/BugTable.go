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

type BugTable struct {
	Component   *components.Component `json:"component"`
	Collapsed   bool                  `json:"collapsed"`
	bugs        []*app_types.Bug      `json:"-"`
	empty       string                `json:"-"`
	initialized bool                  `json:"-"`
	events      *tableEvents          `json:"-"`
}

func NewBugTable() *BugTable {

	element := dom.GetDocument().CreateElement("bug-table")
	component := components.NewComponent(element)

	return &BugTable{
		Component: &component,
		bugs:      make([]*app_types.Bug, 0),
	}

}

func (table *BugTable) SetBugs(bugs []*app_types.Bug, is_collapsed bool) {

	table.bugs = bugs
	table.Collapsed = is_collapsed
	table.Render()

}

func (table *BugTable) Disable() bool {
	return false
}

func (table *BugTable) Enable() bool {
	return false
}

func (table *BugTable) SetScheduler(scheduler interfaces.Scheduler) {

	if table.Component != nil {
		table.Component.SetScheduler(scheduler)
	}

}

func (table *BugTable) Mount() bool {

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

func (table *BugTable) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && table.Component != nil && table.Component.Element != nil {

		if utils.MatchesQuery(table.Component.Element, selectors[0]) == true {
			return table
		}

	}

	return nil

}

func (table *BugTable) Render() *dom.Element {

	if table.Component == nil || table.Component.Element == nil {
		return nil
	} else {

		if len(table.bugs) == 0 {

			empty := table.empty

			if empty == "" {
				empty = "No bug reports recorded yet."
			}

			table.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return table.Component.Element

		}

		grouped := make(map[string][]int)
		package_paths := make([]string, 0)

		for index, bug := range table.bugs {

			if bug == nil {
				continue
			}

			package_path := bug.PackagePath()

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
		html += "<th>File</th><th>Symbol</th><th>State</th><th>Description</th>"
		html += "</tr></thead>"

		for _, package_path := range package_paths {

			label := package_path

			if label == "" {
				label = "."
			}

			html += "<tbody data-package=\"" + utils_fmt.SanitizeContent(package_path) + "\">"
			html += "<tr class=\"package-row\"><td colspan=\"4\">" + utils_fmt.SanitizeContent(label) + "</td></tr>"

			for _, index := range grouped[package_path] {

				bug := table.bugs[index]

				state := "open"
				state_tone := "error"

				if bug.IsFixed == true {

					state = "fixed"
					state_tone = "success"

				}

				html += "<tr data-key=\"" + strconv.Itoa(index) + "\" data-state=\"" + state + "\">"
				html += "<td>" + utils_fmt.SanitizeContent(strings.TrimPrefix(bug.File, "./")) + "</td>"
				html += "<td>" + utils_fmt.SanitizeContent(bug.Symbol) + "</td>"
				html += "<td><span data-role=\"state\" data-tone=\"" + state_tone + "\">" + state + "</span></td>"
				html += "<td>" + utils_fmt.SanitizeContent(bug.Description) + "</td>"
				html += "</tr>"

			}

			html += "</tbody>"

		}

		html += "</table></div>"
		table.Component.Element.SetInnerHTML(html)

		return table.Component.Element

	}
}

func (table *BugTable) String() string {

	if table.Component == nil || table.Component.Element == nil {
		return ""
	} else {

		return "<bug-table>" + table.Component.Element.InnerHTML + "</bug-table>"

	}
}

func (table *BugTable) Unmount() bool {

	if table.events != nil {

		table.events.Detach(table.Component)
		table.events = nil

	}

	return true

}
