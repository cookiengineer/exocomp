//go:build wasm

package controllers

import "encoding/json"
import app_components "exocomp-app/components"
import app_types "exocomp-app/types"
import "sort"
import "strconv"
import "strings"
import "time"

import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/app"
import "github.com/cookiengineer/gooey/components/interfaces"

type Assets struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Table           *app_components.AssetTable
	Sidebar         *app_components.AssetsSidebar
	Dialog          *detailDialog
	Reports         []*app_types.Asset
	visible_reports []*app_types.Asset
	Query           string
	Type            string
	Scope           string
	Tested          string
	Confidence      string
	running         bool
	generation      int

	filterListener *components.EventListener
	selectListener *components.EventListener
}

func NewAssets(main *app.Main, view interfaces.View, config *app_types.Config) *Assets {

	var table *app_components.AssetTable = nil
	var sidebar *app_components.AssetsSidebar = nil

	if view != nil {

		if component := view.Query("section > asset-table"); component != nil {
			table, _ = components.UnwrapComponent[*app_components.AssetTable](component)
		}

		if component := view.Query("section > assets-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.AssetsSidebar](component)
		}

	}

	return &Assets{
		Main:       main,
		Config:     config,
		View:       view,
		Table:      table,
		Sidebar:    sidebar,
		Dialog:     newDetailDialog(view, "asset-detail"),
		Reports:    make([]*app_types.Asset, 0),
		Type:       "all",
		Scope:      "all",
		Tested:     "all",
		Confidence: "all",
		running:    false,
	}

}

func (assets *Assets) Name() string {
	return "assets"
}

func (assets *Assets) Enter() bool {

	renderNavigationRole(assets.Main, assets.Config)

	assets.Dialog.Attach()

	if assets.Sidebar != nil {

		assets.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				assets.Query = value
				assets.Render()

			} else if name == "type" {

				assets.Type = value
				assets.Render()

			} else if name == "scope" {

				assets.Scope = value
				assets.Render()

			} else if name == "tested" {

				assets.Tested = value
				assets.Render()

			} else if name == "confidence" {

				assets.Confidence = value
				assets.Render()

			}

		}, false)

		assets.Sidebar.Component.AddEventListener("change-filter", assets.filterListener)

	}

	if assets.Table != nil {

		assets.selectListener = components.ToEventListener(func(event string, attributes map[string]any) {

			key, _ := attributes["key"].(string)
			index, err := strconv.Atoi(key)

			if err == nil && index >= 0 && index < len(assets.visible_reports) {
				assets.showAsset(assets.visible_reports[index])
			}

		}, false)

		assets.Table.Component.AddEventListener("select-record", assets.selectListener)

	}

	assets.Render()

	assets.running = true
	assets.generation = assets.generation + 1

	go assets.loop(assets.generation)

	return true

}

func (assets *Assets) Leave() bool {

	assets.running = false
	assets.Dialog.Detach()

	if assets.Sidebar != nil && assets.filterListener != nil {

		assets.Sidebar.Component.RemoveEventListener("change-filter", assets.filterListener)
		assets.filterListener = nil

	}

	if assets.Table != nil && assets.selectListener != nil {

		assets.Table.Component.RemoveEventListener("select-record", assets.selectListener)
		assets.selectListener = nil

	}

	return true

}

func (assets *Assets) Update() {

	assets.fetchReports()
	assets.Render()

}

func (assets *Assets) Render() {

	if assets.Table == nil {
		return
	}

	visible := assets.visible()
	assets.visible_reports = visible
	assets.Table.SetAssets(visible)

}

func (assets *Assets) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for assets.running == true && assets.generation == generation {

		assets.Update()
		time.Sleep(5 * time.Second)

	}

}

func (assets *Assets) fetchReports() {

	response, err := assets.Main.Client.Read("/api/session/assets")

	if err != nil || response == nil {
		return
	}

	reports := make([]*app_types.Asset, 0)

	if json.Unmarshal(response.Body, &reports) != nil {
		return
	}

	assets.Reports = reports

}

func (assets *Assets) visible() []*app_types.Asset {

	query := strings.ToLower(strings.TrimSpace(assets.Query))
	result := make([]*app_types.Asset, 0)

	for _, report := range assets.Reports {

		if report == nil {
			continue
		}

		if assets.Type != "all" && assets.Type != "" && report.Type != assets.Type {
			continue
		}

		if assets.Scope == "in" && report.InScope == false {
			continue
		} else if assets.Scope == "out" && report.InScope == true {
			continue
		}

		if assets.Tested == "tested" && report.Tested == false {
			continue
		} else if assets.Tested == "untested" && report.Tested == true {
			continue
		}

		if assets.Confidence != "all" && assets.Confidence != "" && report.Confidence != assets.Confidence {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(strings.Join([]string{
				report.ID,
				report.Type,
				report.Value,
				report.Domain,
				report.IP,
				report.URL,
				report.Endpoint,
				report.Source,
				strings.Join(report.Technology, " "),
				strings.Join(report.Tags, " "),
			}, " "))

			if strings.Contains(haystack, query) == false {
				continue
			}

		}

		result = append(result, report)

	}

	return result

}

func (assets *Assets) showAsset(asset *app_types.Asset) {

	if asset == nil {
		return
	}

	first_seen := ""
	last_seen := ""

	if asset.FirstSeen.IsZero() == false {
		first_seen = asset.FirstSeen.Format("2006-01-02 15:04:05")
	}

	if asset.LastSeen.IsZero() == false {
		last_seen = asset.LastSeen.Format("2006-01-02 15:04:05")
	}

	scope := "out of scope"

	if asset.InScope == true {
		scope = "in scope"
	}

	tested := "no"

	if asset.Tested == true {
		tested = "yes"
	}

	props := make([]string, 0)
	prop_keys := make([]string, 0)

	for key := range asset.Props {
		prop_keys = append(prop_keys, key)
	}

	sort.Strings(prop_keys)

	for _, key := range prop_keys {
		props = append(props, key+"="+asset.Props[key])
	}

	record := detailRecord{}
	record.Add("ID", asset.ID)
	record.Add("Type", asset.Type)
	record.Add("Value", asset.Value)
	record.Add("Parent ID", asset.ParentID)
	record.Add("Domain", asset.Domain)
	record.Add("IP", asset.IP)

	if asset.Port > 0 {
		record.Add("Port", strconv.Itoa(asset.Port))
	}

	record.Add("URL", asset.URL)
	record.Add("Endpoint", asset.Endpoint)
	record.Add("Source", asset.Source)
	record.Add("Confidence", asset.Confidence)
	record.Add("Scope", scope)
	record.Add("Tested", tested)
	record.Add("First Seen", first_seen)
	record.Add("Last Seen", last_seen)
	record.Add("Technology", strings.Join(asset.Technology, ", "))
	record.Add("Tags", strings.Join(asset.Tags, ", "))
	record.Add("Props", strings.Join(props, "\n"))

	assets.Dialog.Show("Asset · "+asset.Value, record.HTML())

}
