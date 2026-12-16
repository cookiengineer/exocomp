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

type Samples struct {
	Main            *app.Main
	View            interfaces.View
	Config          *app_types.Config
	Table           *app_components.SampleTable
	Sidebar         *app_components.SamplesSidebar
	Dialog          *detailDialog
	Reports         []*app_types.SampleSummary
	visible_reports []*app_types.SampleSummary
	Query           string
	Format          string
	running         bool
	generation      int

	filterListener *components.EventListener
	selectListener *components.EventListener
}

func NewSamples(main *app.Main, view interfaces.View, config *app_types.Config) *Samples {

	var table *app_components.SampleTable = nil
	var sidebar *app_components.SamplesSidebar = nil

	if view != nil {

		if component := view.Query("section > sample-table"); component != nil {
			table, _ = components.UnwrapComponent[*app_components.SampleTable](component)
		}

		if component := view.Query("section > samples-sidebar"); component != nil {
			sidebar, _ = components.UnwrapComponent[*app_components.SamplesSidebar](component)
		}

	}

	return &Samples{
		Main:    main,
		Config:  config,
		View:    view,
		Table:   table,
		Sidebar: sidebar,
		Dialog:  newDetailDialog(view, "sample-detail"),
		Reports: make([]*app_types.SampleSummary, 0),
		Format:  "all",
		running: false,
	}

}

func (samples *Samples) Name() string {
	return "samples"
}

func (samples *Samples) Enter() bool {

	renderNavigationRole(samples.Main, samples.Config)

	samples.Dialog.Attach()

	if samples.Sidebar != nil {

		samples.filterListener = components.ToEventListener(func(event string, attributes map[string]any) {

			name, _ := attributes["name"].(string)
			value, _ := attributes["value"].(string)

			if name == "query" {

				samples.Query = value
				samples.Render()

			} else if name == "format" {

				samples.Format = value
				samples.Render()

			}

		}, false)

		samples.Sidebar.Component.AddEventListener("change-filter", samples.filterListener)

	}

	if samples.Table != nil {

		samples.selectListener = components.ToEventListener(func(event string, attributes map[string]any) {

			key, _ := attributes["key"].(string)
			index, err := strconv.Atoi(key)

			if err == nil && index >= 0 && index < len(samples.visible_reports) {
				samples.showSample(samples.visible_reports[index])
			}

		}, false)

		samples.Table.Component.AddEventListener("select-record", samples.selectListener)

	}

	samples.Render()

	samples.running = true
	samples.generation = samples.generation + 1

	go samples.loop(samples.generation)

	return true

}

func (samples *Samples) Leave() bool {

	samples.running = false
	samples.Dialog.Detach()

	if samples.Sidebar != nil && samples.filterListener != nil {

		samples.Sidebar.Component.RemoveEventListener("change-filter", samples.filterListener)
		samples.filterListener = nil

	}

	if samples.Table != nil && samples.selectListener != nil {

		samples.Table.Component.RemoveEventListener("select-record", samples.selectListener)
		samples.selectListener = nil

	}

	return true

}

func (samples *Samples) Update() {

	samples.fetchReports()
	samples.Render()

}

func (samples *Samples) Render() {

	if samples.Table == nil {
		return
	}

	visible := samples.visible()
	samples.visible_reports = visible
	samples.Table.SetSamples(visible)

}

func (samples *Samples) loop(generation int) {

	time.Sleep(500 * time.Millisecond)

	for samples.running == true && samples.generation == generation {

		samples.Update()
		time.Sleep(5 * time.Second)

	}

}

func (samples *Samples) fetchReports() {

	response, err := samples.Main.Client.Read("/api/session/samples")

	if err != nil || response == nil {
		return
	}

	reports := make([]*app_types.SampleSummary, 0)

	if json.Unmarshal(response.Body, &reports) != nil {
		return
	}

	samples.Reports = reports

}

func (samples *Samples) visible() []*app_types.SampleSummary {

	query := strings.ToLower(strings.TrimSpace(samples.Query))
	result := make([]*app_types.SampleSummary, 0)

	for _, report := range samples.Reports {

		if report == nil {
			continue
		}

		if samples.Format != "all" && samples.Format != "" && report.Format != samples.Format {
			continue
		}

		if query != "" {

			haystack := strings.ToLower(strings.Join([]string{
				report.ID,
				report.SHA256,
				report.Filename,
				report.Format,
				report.Source,
				report.Family,
				report.Classification,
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

func (samples *Samples) showSample(sample *app_types.SampleSummary) {

	if sample == nil {
		return
	}

	created := ""
	updated := ""

	if sample.CreatedAt.IsZero() == false {
		created = sample.CreatedAt.Format("2006-01-02 15:04:05")
	}

	if sample.UpdatedAt.IsZero() == false {
		updated = sample.UpdatedAt.Format("2006-01-02 15:04:05")
	}

	record := detailRecord{}
	record.Add("ID", sample.ID)
	record.Add("Filename", sample.Filename)
	record.Add("Format", sample.Format)
	record.Add("Size", strconv.FormatInt(sample.Size, 10)+" B")
	record.Add("SHA-256", sample.SHA256)
	record.Add("Source", sample.Source)
	record.Add("Family", sample.Family)
	record.Add("Classification", sample.Classification)
	record.Add("Tags", strings.Join(sample.Tags, ", "))
	record.Add("Artifacts", strconv.Itoa(sample.ArtifactCount))
	record.Add("Behaviors", strconv.Itoa(sample.BehaviorCount))
	record.Add("IOCs", strconv.Itoa(sample.IOCCount))
	record.Add("TTPs", strconv.Itoa(sample.TTPCount))
	record.Add("Detections", strconv.Itoa(sample.DetectionCount))
	record.Add("Created", created)
	record.Add("Updated", updated)

	samples.Dialog.Show("Sample · "+sample.Filename, record.HTML())

}
