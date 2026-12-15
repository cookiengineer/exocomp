//go:build wasm

package controllers

import "encoding/json"
import app_components "exocomp-app/components"
import app_types "exocomp-app/types"
import "strconv"
import "strings"
import "time"

import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/app"
import "github.com/cookiengineer/gooey/components/interfaces"

type Facts struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Table           *app_components.FactTable
	Sidebar         *app_components.FactsSidebar
	Dialog          *detailDialog
	Reports         []*app_types.Fact
	visible_reports []*app_types.Fact
	Query           string
	Kind            string
	Confidence      string
	Confirmed       string
	running         bool
	generation      int

	filterListener *components.EventListener
	selectListener *components.EventListener
}

func NewFacts(main *app.Main, view interfaces.View, config *app_types.Config) *Facts {

	var table *app_components.FactTable = nil
	var sidebar *app_components.FactsSidebar = nil

	if view != nil {

		if component := view.Query("section > fact-table"); component != nil {
			table, _ = components.UnwrapComponent[*app_components.FactTable](component)
		}

		if component := view.Query("section > facts-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.FactsSidebar](component)
		}

	}

	return &Facts{
		Main:       main,
		Config:     config,
		View:       view,
		Table:      table,
		Sidebar:    sidebar,
		Dialog:     newDetailDialog(view, "fact-detail"),
		Reports:    make([]*app_types.Fact, 0),
		Kind:       "all",
		Confidence: "all",
		Confirmed:  "all",
		running:    false,
	}

}

func (facts *Facts) Name() string {
	return "facts"
}

func (facts *Facts) Enter() bool {

	renderNavigationRole(facts.Main, facts.Config)

	facts.Dialog.Attach()

	if facts.Sidebar != nil {

		facts.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				facts.Query = value
				facts.Render()

			} else if name == "kind" {

				facts.Kind = value
				facts.Render()

			} else if name == "confidence" {

				facts.Confidence = value
				facts.Render()

			} else if name == "confirmed" {

				facts.Confirmed = value
				facts.Render()

			}

		}, false)

		facts.Sidebar.Component.AddEventListener("change-filter", facts.filterListener)

	}

	if facts.Table != nil {

		facts.selectListener = components.ToEventListener(func(event string, attributes map[string]any) {

			key, _ := attributes["key"].(string)
			index, err := strconv.Atoi(key)

			if err == nil && index >= 0 && index < len(facts.visible_reports) {
				facts.showFact(facts.visible_reports[index])
			}

		}, false)

		facts.Table.Component.AddEventListener("select-record", facts.selectListener)

	}

	facts.Render()

	facts.running = true
	facts.generation = facts.generation + 1

	go facts.loop(facts.generation)

	return true

}

func (facts *Facts) Leave() bool {

	facts.running = false
	facts.Dialog.Detach()

	if facts.Sidebar != nil && facts.filterListener != nil {

		facts.Sidebar.Component.RemoveEventListener("change-filter", facts.filterListener)
		facts.filterListener = nil

	}

	if facts.Table != nil && facts.selectListener != nil {

		facts.Table.Component.RemoveEventListener("select-record", facts.selectListener)
		facts.selectListener = nil

	}

	return true

}

func (facts *Facts) Update() {

	facts.fetchReports()
	facts.Render()

}

func (facts *Facts) Render() {

	if facts.Table == nil {
		return
	}

	visible := facts.visible()
	facts.visible_reports = visible
	facts.Table.SetFacts(visible)

}

func (facts *Facts) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for facts.running == true && facts.generation == generation {

		facts.Update()
		time.Sleep(5 * time.Second)

	}

}

func (facts *Facts) fetchReports() {

	response, err := facts.Main.Client.Read("/api/session/facts")

	if err != nil || response == nil {
		return
	}

	reports := make([]*app_types.Fact, 0)

	if json.Unmarshal(response.Body, &reports) != nil {
		return
	}

	facts.Reports = reports

}

func (facts *Facts) visible() []*app_types.Fact {

	query := strings.ToLower(strings.TrimSpace(facts.Query))
	result := make([]*app_types.Fact, 0)

	for _, report := range facts.Reports {

		if report == nil {
			continue
		}

		if facts.Kind != "all" && facts.Kind != "" && report.Kind != facts.Kind {
			continue
		}

		if facts.Confidence != "all" && facts.Confidence != "" && report.Confidence != facts.Confidence {
			continue
		}

		if facts.Confirmed == "confirmed" && report.ConfirmedAt.IsZero() == true {
			continue
		} else if facts.Confirmed == "unconfirmed" && report.ConfirmedAt.IsZero() == false {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(strings.Join([]string{
				report.ID,
				report.Summary,
				report.Detail,
				report.Kind,
				report.Confidence,
				report.Evidence,
				report.Source,
				strings.Join(report.Tags, " "),
				strings.Join(report.AssetIDs, " "),
				strings.Join(report.FindingIDs, " "),
			}, " "))

			if strings.Contains(haystack, query) == false {
				continue
			}

		}

		result = append(result, report)

	}

	return result

}

func (facts *Facts) showFact(fact *app_types.Fact) {

	if fact == nil {
		return
	}

	created := ""
	updated := ""
	confirmed := ""

	if fact.CreatedAt.IsZero() == false {
		created = fact.CreatedAt.Format("2006-01-02 15:04:05")
	}

	if fact.UpdatedAt.IsZero() == false {
		updated = fact.UpdatedAt.Format("2006-01-02 15:04:05")
	}

	if fact.ConfirmedAt.IsZero() == false {
		confirmed = fact.ConfirmedAt.Format("2006-01-02 15:04:05")
	}

	record := detailRecord{}
	record.Add("ID", fact.ID)
	record.Add("Summary", fact.Summary)
	record.Add("Kind", fact.Kind)
	record.Add("Confidence", fact.Confidence)
	record.Add("Source", fact.Source)
	record.Add("Tags", strings.Join(fact.Tags, ", "))
	record.Add("Asset IDs", strings.Join(fact.AssetIDs, ", "))
	record.Add("Finding IDs", strings.Join(fact.FindingIDs, ", "))
	record.Add("Created", created)
	record.Add("Updated", updated)
	record.Add("Confirmed", confirmed)
	record.Add("Confirmed By", fact.ConfirmedBy)
	record.Add("Detail", fact.Detail)
	record.Add("Evidence", fact.Evidence)

	facts.Dialog.Show("Fact · "+fact.ID, record.HTML())

}
