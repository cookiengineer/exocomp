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

type Bugs struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Table           *app_components.BugTable
	Sidebar         *app_components.BugsSidebar
	Dialog          *detailDialog
	Reports         []*app_types.Bug
	visible_reports []*app_types.Bug
	Query           string
	Status          string
	Collapsed       bool
	running         bool
	generation      int

	filterListener   *components.EventListener
	collapseListener *components.EventListener
	selectListener   *components.EventListener
}

func NewBugs(main *app.Main, view interfaces.View, config *app_types.Config) *Bugs {

	var table *app_components.BugTable = nil
	var sidebar *app_components.BugsSidebar = nil

	if view != nil {

		if component := view.Query("section > bug-table"); component != nil {
			table, _ = components.UnwrapComponent[*app_components.BugTable](component)
		}

		if component := view.Query("section > bugs-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.BugsSidebar](component)
		}

	}

	return &Bugs{
		Main:    main,
		Config:  config,
		View:    view,
		Table:   table,
		Sidebar: sidebar,
		Dialog:  newDetailDialog(view, "bug-detail"),
		Reports: make([]*app_types.Bug, 0),
		Status:  "all",
		running: false,
	}

}

func (bugs *Bugs) Name() string {
	return "bugs"
}

func (bugs *Bugs) Enter() bool {

	renderNavigationRole(bugs.Main, bugs.Config)

	bugs.Dialog.Attach()

	if bugs.Sidebar != nil {

		bugs.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				bugs.Query = value
				bugs.Render()

			} else if name == "status" {

				bugs.Status = value
				bugs.Render()

			}

		}, false)

		bugs.collapseListener = components.ToEventListener(func(event string, attributes map[string]any) {

			bugs.Collapsed = bugs.Collapsed == false
			bugs.Sidebar.SetCollapsed(bugs.Collapsed)
			bugs.Render()

		}, false)

		bugs.Sidebar.Component.AddEventListener("change-filter", bugs.filterListener)
		bugs.Sidebar.Component.AddEventListener("toggle-collapse", bugs.collapseListener)

	}

	if bugs.Table != nil {

		bugs.selectListener = components.ToEventListener(func(event string, attributes map[string]any) {

			key, _ := attributes["key"].(string)
			index, err := strconv.Atoi(key)

			if err == nil && index >= 0 && index < len(bugs.visible_reports) {
				bugs.showBug(bugs.visible_reports[index])
			}

		}, false)

		bugs.Table.Component.AddEventListener("select-record", bugs.selectListener)

	}

	bugs.Render()

	bugs.running = true
	bugs.generation = bugs.generation + 1

	go bugs.loop(bugs.generation)

	return true

}

func (bugs *Bugs) Leave() bool {

	bugs.running = false
	bugs.Dialog.Detach()

	if bugs.Sidebar != nil {

		if bugs.filterListener != nil {

			bugs.Sidebar.Component.RemoveEventListener("change-filter", bugs.filterListener)
			bugs.filterListener = nil

		}

		if bugs.collapseListener != nil {

			bugs.Sidebar.Component.RemoveEventListener("toggle-collapse", bugs.collapseListener)
			bugs.collapseListener = nil

		}

	}

	if bugs.Table != nil && bugs.selectListener != nil {

		bugs.Table.Component.RemoveEventListener("select-record", bugs.selectListener)
		bugs.selectListener = nil

	}

	return true

}

func (bugs *Bugs) Update() {

	bugs.fetchReports()
	bugs.Render()

}

func (bugs *Bugs) Render() {

	if bugs.Table == nil {
		return
	}

	visible := bugs.visible()
	bugs.visible_reports = visible
	bugs.Table.SetBugs(visible, bugs.Collapsed)

}

func (bugs *Bugs) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for bugs.running == true && bugs.generation == generation {

		bugs.Update()
		time.Sleep(5 * time.Second)

	}

}

func (bugs *Bugs) fetchReports() {

	response, err := bugs.Main.Client.Read("/api/session/bugs")

	if err != nil || response == nil {
		return
	}

	raw := make(map[string]map[string]app_types.Bug)

	if json.Unmarshal(response.Body, &raw) != nil {
		return
	}

	reports := make([]*app_types.Bug, 0)

	for _, symbols := range raw {

		for _, bug := range symbols {

			report := bug
			reports = append(reports, &report)

		}

	}

	sort.SliceStable(reports, func(a int, b int) bool {

		if reports[a].File != reports[b].File {
			return reports[a].File < reports[b].File
		} else if reports[a].Symbol != reports[b].Symbol {
			return reports[a].Symbol < reports[b].Symbol
		} else {
			return reports[a].Description < reports[b].Description
		}

	})

	bugs.Reports = reports

}

func (bugs *Bugs) visible() []*app_types.Bug {

	query := strings.ToLower(strings.TrimSpace(bugs.Query))
	result := make([]*app_types.Bug, 0)

	for _, report := range bugs.Reports {

		if report == nil {
			continue
		}

		if bugs.Status == "open" && report.IsFixed == true {
			continue
		} else if bugs.Status == "fixed" && report.IsFixed == false {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(report.PackagePath() + " " + report.File + " " + report.Symbol + " " + report.Description)

			if strings.Contains(haystack, query) == false {
				continue
			}

		}

		result = append(result, report)

	}

	return result

}

func (bugs *Bugs) showBug(bug *app_types.Bug) {

	if bug == nil {
		return
	}

	status := "open"

	if bug.IsFixed == true {
		status = "fixed"
	}

	record := detailRecord{}
	record.Add("Package", bug.PackagePath())
	record.Add("File", strings.TrimPrefix(bug.File, "./"))
	record.Add("Symbol", bug.Symbol)
	record.Add("State", status)
	record.Add("Description", bug.Description)

	bugs.Dialog.Show("Bug · "+bug.Symbol, record.HTML())

}
