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

type Findings struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Table           *app_components.FindingTable
	Sidebar         *app_components.FindingsSidebar
	Reports         []*app_types.FindingSummary
	visible_reports []*app_types.FindingSummary
	Query           string
	Severity        string
	Status          string
	Confidence      string
	Proof           string
	running         bool
	generation      int

	filterListener *components.EventListener
}

func NewFindings(main *app.Main, view interfaces.View, config *app_types.Config) *Findings {

	var table *app_components.FindingTable = nil
	var sidebar *app_components.FindingsSidebar = nil

	if view != nil {

		if component := view.Query("section > finding-table"); component != nil {
			table, _ = components.UnwrapComponent[*app_components.FindingTable](component)
		}

		if component := view.Query("section > findings-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.FindingsSidebar](component)
		}

	}

	return &Findings{
		Main:       main,
		Config:     config,
		View:       view,
		Table:      table,
		Sidebar:    sidebar,
		Reports:    make([]*app_types.FindingSummary, 0),
		Severity:   "all",
		Status:     "all",
		Confidence: "all",
		Proof:      "all",
		running:    false,
	}

}

func (findings *Findings) Name() string {
	return "findings"
}

func (findings *Findings) Enter() bool {

	renderNavigationRole(findings.Main, findings.Config)

	if findings.Sidebar != nil {

		findings.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				findings.Query = value
				findings.Render()

			} else if name == "severity" {

				findings.Severity = value
				findings.Render()

			} else if name == "status" {

				findings.Status = value
				findings.Render()

			} else if name == "confidence" {

				findings.Confidence = value
				findings.Render()

			} else if name == "proof" {

				findings.Proof = value
				findings.Render()

			}

		}, false)

		findings.Sidebar.Component.AddEventListener("change-filter", findings.filterListener)

	}

	findings.Render()

	findings.running = true
	findings.generation = findings.generation + 1

	go findings.loop(findings.generation)

	return true

}

func (findings *Findings) Leave() bool {

	findings.running = false

	if findings.Sidebar != nil && findings.filterListener != nil {

		findings.Sidebar.Component.RemoveEventListener("change-filter", findings.filterListener)
		findings.filterListener = nil

	}

	return true

}

func (findings *Findings) Update() {

	findings.fetchReports()
	findings.Render()

}

func (findings *Findings) Render() {

	if findings.Table == nil {
		return
	}

	visible := findings.visible()
	findings.visible_reports = visible
	findings.Table.SetFindings(visible)

}

func (findings *Findings) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for findings.running == true && findings.generation == generation {

		findings.Update()
		time.Sleep(5 * time.Second)

	}

}

func (findings *Findings) fetchReports() {

	response, err := findings.Main.Client.Read("/api/session/findings")

	if err != nil || response == nil {
		return
	}

	reports := make([]*app_types.FindingSummary, 0)

	if json.Unmarshal(response.Body, &reports) != nil {
		return
	}

	findings.Reports = reports

}

func (findings *Findings) visible() []*app_types.FindingSummary {

	query := strings.ToLower(strings.TrimSpace(findings.Query))
	result := make([]*app_types.FindingSummary, 0)

	for _, report := range findings.Reports {

		if report == nil {
			continue
		}

		if findings.Severity != "all" && findings.Severity != "" && report.Severity != findings.Severity {
			continue
		}

		if findings.Status != "all" && findings.Status != "" && report.Status != findings.Status {
			continue
		}

		if findings.Confidence != "all" && findings.Confidence != "" && report.Confidence != findings.Confidence {
			continue
		}

		if findings.Proof != "all" && findings.Proof != "" && report.ProofBasis != findings.Proof {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(strings.Join([]string{
				report.ID,
				report.Title,
				report.Severity,
				report.Status,
				report.Confidence,
				report.ProofBasis,
				report.VulnClass,
				report.CWE,
				report.Endpoint,
				report.Parameter,
				strings.Join(report.AssetIDs, " "),
			}, " "))

			if strings.Contains(haystack, query) == false {
				continue
			}

		}

		result = append(result, report)

	}

	return result

}
