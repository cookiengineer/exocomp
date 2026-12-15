//go:build wasm

package components

import app_types "exocomp-app/types"
import utils_fmt "exocomp-app/utils/fmt"
import utils_path "exocomp-app/utils/path"
import "sort"
import "strconv"
import "strings"
import "time"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type ChangelogTable struct {
	Component   *components.Component       `json:"component"`
	Collapsed   bool                        `json:"collapsed"`
	entries     []*app_types.ChangelogEntry `json:"-"`
	empty       string                      `json:"-"`
	initialized bool                        `json:"-"`
	events      *tableEvents                `json:"-"`
}

func NewChangelogTable() *ChangelogTable {

	element := dom.GetDocument().CreateElement("changelog-table")
	component := components.NewComponent(element)

	return &ChangelogTable{
		Component: &component,
		entries:   make([]*app_types.ChangelogEntry, 0),
	}

}

func (table *ChangelogTable) SetChangelog(entries []*app_types.ChangelogEntry, is_collapsed bool) {

	table.entries = entries
	table.Collapsed = is_collapsed
	table.Render()

}

func (table *ChangelogTable) Disable() bool {
	return false
}

func (table *ChangelogTable) Enable() bool {
	return false
}

func (table *ChangelogTable) SetScheduler(scheduler interfaces.Scheduler) {

	if table.Component != nil {
		table.Component.SetScheduler(scheduler)
	}

}

func (table *ChangelogTable) Mount() bool {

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

func (table *ChangelogTable) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && table.Component != nil && table.Component.Element != nil {

		if utils.MatchesQuery(table.Component.Element, selectors[0]) == true {
			return table
		}

	}

	return nil

}

func (table *ChangelogTable) Render() *dom.Element {

	if table.Component == nil || table.Component.Element == nil {
		return nil
	} else {

		if len(table.entries) == 0 {

			empty := table.empty

			if empty == "" {
				empty = "No changelog entries recorded yet."
			}

			table.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return table.Component.Element

		}

		grouped := make(map[string][]int)
		package_paths := make([]string, 0)

		for index, entry := range table.entries {

			if entry == nil {
				continue
			}

			package_path := entry.PackagePath()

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
		html += "<th>Date</th><th>Type</th><th>File</th><th>Symbol</th><th>Description</th>"
		html += "</tr></thead>"

		for _, package_path := range package_paths {

			label := package_path

			if label == "" {
				label = "."
			}

			indexes := grouped[package_path]

			sort.SliceStable(indexes, func(a int, b int) bool {

				entry_a := table.entries[indexes[a]]
				entry_b := table.entries[indexes[b]]

				if entry_a.Date.Equal(entry_b.Date) == false {
					return entry_a.Date.After(entry_b.Date)
				} else if entry_a.File != entry_b.File {
					return entry_a.File < entry_b.File
				} else if entry_a.Symbol != entry_b.Symbol {
					return entry_a.Symbol < entry_b.Symbol
				} else if entry_a.Type != entry_b.Type {
					return entry_a.Type < entry_b.Type
				} else {
					return entry_a.Description < entry_b.Description
				}

			})

			html += "<tbody data-package=\"" + utils_fmt.SanitizeContent(package_path) + "\">"
			html += "<tr class=\"package-row\"><td colspan=\"5\">" + utils_fmt.SanitizeContent(label) + "</td></tr>"

			for _, index := range indexes {

				entry := table.entries[index]
				date_text := ""
				datetime := ""

				if entry.Date.IsZero() == false {

					date_text = entry.Date.Format("2006-01-02")
					datetime = entry.Date.Format(time.RFC3339)

				}

				html += "<tr data-key=\"" + strconv.Itoa(index) + "\">"
				html += "<td><time datetime=\"" + utils_fmt.SanitizeContent(datetime) + "\">" + utils_fmt.SanitizeContent(date_text) + "</time></td>"
				html += "<td><span data-role=\"entry-type\">" + utils_fmt.SanitizeContent(entry.Type) + "</span></td>"
				html += "<td>" + utils_fmt.SanitizeContent(strings.TrimPrefix(entry.File, "./")) + "</td>"
				html += "<td>" + utils_fmt.SanitizeContent(entry.Symbol) + "</td>"
				html += "<td>" + utils_fmt.SanitizeContent(entry.Description) + "</td>"
				html += "</tr>"

			}

			html += "</tbody>"

		}

		html += "</table></div>"
		table.Component.Element.SetInnerHTML(html)

		return table.Component.Element

	}
}

func (table *ChangelogTable) String() string {

	if table.Component == nil || table.Component.Element == nil {
		return ""
	} else {

		return "<changelog-table>" + table.Component.Element.InnerHTML + "</changelog-table>"

	}
}

func (table *ChangelogTable) Unmount() bool {

	if table.events != nil {

		table.events.Detach(table.Component)
		table.events = nil

	}

	return true

}
