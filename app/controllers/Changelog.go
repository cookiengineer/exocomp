//go:build wasm

package controllers

import "encoding/json"
import app_components "exocomp-app/components"
import app_types "exocomp-app/types"
import "strings"
import "time"

import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/app"
import "github.com/cookiengineer/gooey/components/interfaces"

type Changelog struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Table           *app_components.ChangelogTable
	Sidebar         *app_components.ChangelogSidebar
	Reports         []*app_types.ChangelogEntry
	visible_reports []*app_types.ChangelogEntry
	Query           string
	Type            string
	Collapsed       bool
	running         bool
	generation      int

	filterListener   *components.EventListener
	collapseListener *components.EventListener
}

func NewChangelog(main *app.Main, view interfaces.View, config *app_types.Config) *Changelog {

	var table *app_components.ChangelogTable = nil
	var sidebar *app_components.ChangelogSidebar = nil

	if view != nil {

		if component := view.Query("section > changelog-table"); component != nil {
			table, _ = components.UnwrapComponent[*app_components.ChangelogTable](component)
		}

		if component := view.Query("section > changelog-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.ChangelogSidebar](component)
		}

	}

	return &Changelog{
		Main:    main,
		Config:  config,
		View:    view,
		Table:   table,
		Sidebar: sidebar,
		Reports: make([]*app_types.ChangelogEntry, 0),
		Type:    "all",
		running: false,
	}

}

func (changelog *Changelog) Name() string {
	return "changelog"
}

func (changelog *Changelog) Enter() bool {

	renderNavigationRole(changelog.Main, changelog.Config)

	if changelog.Sidebar != nil {

		changelog.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				changelog.Query = value
				changelog.Render()

			} else if name == "type" {

				changelog.Type = value
				changelog.Render()

			}

		}, false)

		changelog.collapseListener = components.ToEventListener(func(event string, attributes map[string]any) {

			changelog.Collapsed = changelog.Collapsed == false
			changelog.Sidebar.SetCollapsed(changelog.Collapsed)
			changelog.Render()

		}, false)

		changelog.Sidebar.Component.AddEventListener("change-filter", changelog.filterListener)
		changelog.Sidebar.Component.AddEventListener("toggle-collapse", changelog.collapseListener)

	}

	changelog.Render()

	changelog.running = true
	changelog.generation = changelog.generation + 1

	go changelog.loop(changelog.generation)

	return true

}

func (changelog *Changelog) Leave() bool {

	changelog.running = false

	if changelog.Sidebar != nil {

		if changelog.filterListener != nil {

			changelog.Sidebar.Component.RemoveEventListener("change-filter", changelog.filterListener)
			changelog.filterListener = nil

		}

		if changelog.collapseListener != nil {

			changelog.Sidebar.Component.RemoveEventListener("toggle-collapse", changelog.collapseListener)
			changelog.collapseListener = nil

		}

	}

	return true

}

func (changelog *Changelog) Update() {

	changelog.fetchReports()
	changelog.Render()

}

func (changelog *Changelog) Render() {

	if changelog.Table == nil {
		return
	}

	visible := changelog.visible()
	changelog.visible_reports = visible
	changelog.Table.SetChangelog(visible, changelog.Collapsed)

}

func (changelog *Changelog) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for changelog.running == true && changelog.generation == generation {

		changelog.Update()
		time.Sleep(5 * time.Second)

	}

}

func (changelog *Changelog) fetchReports() {

	response, err := changelog.Main.Client.Read("/api/session/changelog")

	if err != nil || response == nil {
		return
	}

	raw := make(map[string]map[string][]app_types.ChangelogEntry)

	if json.Unmarshal(response.Body, &raw) != nil {
		return
	}

	reports := make([]*app_types.ChangelogEntry, 0)

	for _, symbols := range raw {

		for _, entries := range symbols {

			for _, entry := range entries {

				report := entry
				reports = append(reports, &report)

			}

		}

	}

	changelog.Reports = reports

}

func (changelog *Changelog) visible() []*app_types.ChangelogEntry {

	query := strings.ToLower(strings.TrimSpace(changelog.Query))
	result := make([]*app_types.ChangelogEntry, 0)

	for _, report := range changelog.Reports {

		if report == nil {
			continue
		}

		if changelog.Type != "all" && changelog.Type != "" && report.Type != changelog.Type {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(report.PackagePath() + " " + report.Type + " " + report.File + " " + report.Symbol + " " + report.Description)

			if strings.Contains(haystack, query) == false {
				continue
			}

		}

		result = append(result, report)

	}

	return result

}
