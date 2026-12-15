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

type Requirements struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Table           *app_components.RequirementTable
	Sidebar         *app_components.RequirementsSidebar
	Dialog          *detailDialog
	Reports         []*app_types.Requirement
	visible_reports []*app_types.Requirement
	Query           string
	Type            string
	State           string
	Collapsed       bool
	running         bool
	generation      int

	filterListener   *components.EventListener
	collapseListener *components.EventListener
	selectListener   *components.EventListener
}

func NewRequirements(main *app.Main, view interfaces.View, config *app_types.Config) *Requirements {

	var table *app_components.RequirementTable = nil
	var sidebar *app_components.RequirementsSidebar = nil

	if view != nil {

		if component := view.Query("section > requirement-table"); component != nil {
			table, _ = components.UnwrapComponent[*app_components.RequirementTable](component)
		}

		if component := view.Query("section > requirements-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.RequirementsSidebar](component)
		}

	}

	return &Requirements{
		Main:    main,
		Config:  config,
		View:    view,
		Table:   table,
		Sidebar: sidebar,
		Dialog:  newDetailDialog(view, "requirement-detail"),
		Reports: make([]*app_types.Requirement, 0),
		Type:    "all",
		State:   "all",
		running: false,
	}

}

func (requirements *Requirements) Name() string {
	return "requirements"
}

func (requirements *Requirements) Enter() bool {

	renderNavigationRole(requirements.Main, requirements.Config)

	requirements.Dialog.Attach()

	if requirements.Sidebar != nil {

		requirements.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				requirements.Query = value
				requirements.Render()

			} else if name == "type" {

				requirements.Type = value
				requirements.Render()

			} else if name == "state" {

				requirements.State = value
				requirements.Render()

			}

		}, false)

		requirements.collapseListener = components.ToEventListener(func(event string, attributes map[string]any) {

			requirements.Collapsed = requirements.Collapsed == false
			requirements.Sidebar.SetCollapsed(requirements.Collapsed)
			requirements.Render()

		}, false)

		requirements.Sidebar.Component.AddEventListener("change-filter", requirements.filterListener)
		requirements.Sidebar.Component.AddEventListener("toggle-collapse", requirements.collapseListener)

	}

	if requirements.Table != nil {

		requirements.selectListener = components.ToEventListener(func(event string, attributes map[string]any) {

			key, _ := attributes["key"].(string)
			index, err := strconv.Atoi(key)

			if err == nil && index >= 0 && index < len(requirements.visible_reports) {
				requirements.showRequirement(requirements.visible_reports[index])
			}

		}, false)

		requirements.Table.Component.AddEventListener("select-record", requirements.selectListener)

	}

	requirements.Render()

	requirements.running = true
	requirements.generation = requirements.generation + 1

	go requirements.loop(requirements.generation)

	return true

}

func (requirements *Requirements) Leave() bool {

	requirements.running = false
	requirements.Dialog.Detach()

	if requirements.Sidebar != nil {

		if requirements.filterListener != nil {

			requirements.Sidebar.Component.RemoveEventListener("change-filter", requirements.filterListener)
			requirements.filterListener = nil

		}

		if requirements.collapseListener != nil {

			requirements.Sidebar.Component.RemoveEventListener("toggle-collapse", requirements.collapseListener)
			requirements.collapseListener = nil

		}

	}

	if requirements.Table != nil && requirements.selectListener != nil {

		requirements.Table.Component.RemoveEventListener("select-record", requirements.selectListener)
		requirements.selectListener = nil

	}

	return true

}

func (requirements *Requirements) Update() {

	requirements.fetchReports()
	requirements.Render()

}

func (requirements *Requirements) Render() {

	if requirements.Table == nil {
		return
	}

	visible := requirements.visible()
	requirements.visible_reports = visible
	requirements.Table.SetRequirements(visible, requirements.Collapsed)

}

func (requirements *Requirements) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for requirements.running == true && requirements.generation == generation {

		requirements.Update()
		time.Sleep(5 * time.Second)

	}

}

func (requirements *Requirements) fetchReports() {

	response, err := requirements.Main.Client.Read("/api/session/requirements")

	if err != nil || response == nil {
		return
	}

	raw := make(map[string]map[string]app_types.Requirement)

	if json.Unmarshal(response.Body, &raw) != nil {
		return
	}

	reports := make([]*app_types.Requirement, 0)

	for _, symbols := range raw {

		for _, requirement := range symbols {

			report := requirement
			reports = append(reports, &report)

		}

	}

	sort.SliceStable(reports, func(a int, b int) bool {

		if reports[a].File != reports[b].File {
			return reports[a].File < reports[b].File
		} else if reports[a].Symbol != reports[b].Symbol {
			return reports[a].Symbol < reports[b].Symbol
		} else {
			return reports[a].Type < reports[b].Type
		}

	})

	requirements.Reports = reports

}

func (requirements *Requirements) visible() []*app_types.Requirement {

	query := strings.ToLower(strings.TrimSpace(requirements.Query))
	result := make([]*app_types.Requirement, 0)

	for _, report := range requirements.Reports {

		if report == nil {
			continue
		}

		if requirements.Type != "all" && requirements.Type != "" && report.Type != requirements.Type {
			continue
		}

		if requirements.State == "implemented" && report.IsImplemented == false {
			continue
		} else if requirements.State == "unimplemented" && report.IsImplemented == true {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(report.PackagePath() + " " + report.File + " " + report.Symbol + " " + report.Declaration + " " + report.Behavior + " " + report.Type)

			if strings.Contains(haystack, query) == false {
				continue
			}

		}

		result = append(result, report)

	}

	return result

}

func (requirements *Requirements) showRequirement(requirement *app_types.Requirement) {

	if requirement == nil {
		return
	}

	state := "unimplemented"

	if requirement.IsImplemented == true {
		state = "implemented"
	}

	record := detailRecord{}
	record.Add("Package", requirement.PackagePath())
	record.Add("Type", requirement.Type)
	record.Add("File", strings.TrimPrefix(requirement.File, "./"))
	record.Add("Symbol", requirement.Symbol)
	record.Add("State", state)
	record.Add("Declaration", requirement.Declaration)
	record.Add("Behavior", requirement.Behavior)

	requirements.Dialog.Show("Requirement · "+requirement.Symbol, record.HTML())

}
