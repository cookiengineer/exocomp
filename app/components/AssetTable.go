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

type AssetTable struct {
	Component   *components.Component `json:"component"`
	assets      []*app_types.Asset    `json:"-"`
	empty       string                `json:"-"`
	initialized bool                  `json:"-"`
	events      *tableEvents          `json:"-"`
}

func NewAssetTable() *AssetTable {

	element := dom.GetDocument().CreateElement("asset-table")
	component := components.NewComponent(element)

	return &AssetTable{
		Component: &component,
		assets:    make([]*app_types.Asset, 0),
	}

}

func (table *AssetTable) SetAssets(assets []*app_types.Asset) {

	table.assets = assets
	table.Render()

}

func (table *AssetTable) Disable() bool {
	return false
}

func (table *AssetTable) Enable() bool {
	return false
}

func (table *AssetTable) SetScheduler(scheduler interfaces.Scheduler) {

	if table.Component != nil {
		table.Component.SetScheduler(scheduler)
	}

}

func (table *AssetTable) Mount() bool {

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

func (table *AssetTable) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && table.Component != nil && table.Component.Element != nil {

		if utils.MatchesQuery(table.Component.Element, selectors[0]) == true {
			return table
		}

	}

	return nil

}

func (table *AssetTable) Render() *dom.Element {

	if table.Component == nil || table.Component.Element == nil {
		return nil
	} else {

		if len(table.assets) == 0 {

			empty := table.empty

			if empty == "" {
				empty = "No assets recorded yet."
			}

			table.Component.Element.SetInnerHTML("<p class=\"empty\">" + utils_fmt.SanitizeContent(empty) + "</p>")

			return table.Component.Element

		}

		html := "<div class=\"table-scroll\"><table><thead><tr>"
		html += "<th>Type</th><th>Value</th><th>Endpoint</th><th>Source</th><th>Confidence</th><th>Scope</th><th>Tested</th><th>First Seen</th><th>Last Seen</th><th>Technology</th><th>Tags</th>"
		html += "</tr></thead><tbody>"

		for index, asset := range table.assets {

			if asset == nil {
				continue
			}

			endpoint := asset.Endpoint

			if endpoint == "" {
				endpoint = asset.URL
			}

			first_seen := ""

			if asset.FirstSeen.IsZero() == false {
				first_seen = asset.FirstSeen.Format("2006-01-02 15:04:05")
			}

			last_seen := ""

			if asset.LastSeen.IsZero() == false {
				last_seen = asset.LastSeen.Format("2006-01-02 15:04:05")
			}

			scope := "out of scope"
			scope_tone := "muted"

			if asset.InScope == true {

				scope = "in scope"
				scope_tone = "success"

			}

			tested := "no"

			if asset.Tested == true {
				tested = "yes"
			}

			html += "<tr data-key=\"" + strconv.Itoa(index) + "\">"
			html += "<td><span data-role=\"asset-type\">" + utils_fmt.SanitizeContent(asset.Type) + "</span></td>"
			html += "<td>" + utils_fmt.SanitizeContent(asset.Value) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(endpoint) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(asset.Source) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(asset.Confidence) + "</td>"
			html += "<td><span data-role=\"state\" data-tone=\"" + scope_tone + "\">" + scope + "</span></td>"
			html += "<td>" + tested + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(first_seen) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(last_seen) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(strings.Join(asset.Technology, ", ")) + "</td>"
			html += "<td>" + utils_fmt.SanitizeContent(strings.Join(asset.Tags, ", ")) + "</td>"
			html += "</tr>"

		}

		html += "</tbody></table></div>"
		table.Component.Element.SetInnerHTML(html)

		return table.Component.Element

	}
}

func (table *AssetTable) String() string {

	if table.Component == nil || table.Component.Element == nil {
		return ""
	} else {

		return "<asset-table>" + table.Component.Element.InnerHTML + "</asset-table>"

	}
}

func (table *AssetTable) Unmount() bool {

	if table.events != nil {

		table.events.Detach(table.Component)
		table.events = nil

	}

	return true

}
