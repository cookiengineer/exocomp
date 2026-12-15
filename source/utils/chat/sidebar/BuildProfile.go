package sidebar

import "sort"

// BuildProfile creates the activity model for the role profile. Changelog
// entries are newest first, matching the terminal reference.
func BuildProfile(title string, profile Profile, entries []ActivityEntry) Model {

	changelog := make([]ActivityEntry, 0)
	bugs := make([]ActivityEntry, 0)
	assets := make([]ActivityEntry, 0)
	findings := make([]ActivityEntry, 0)

	for _, entry := range entries {

		switch entry.Kind {

		case "bug":
			if profile == ProfileDevelopment && entry.Fixed == false {
				bugs = append(bugs, entry)
			}

		case "changelog":
			if profile == ProfileDevelopment {
				changelog = append(changelog, entry)
			}

		case "asset":
			if profile == ProfilePentest {
				assets = append(assets, entry)
			}

		case "finding":
			if profile == ProfilePentest {
				findings = append(findings, entry)
			}

		}

	}

	sort.SliceStable(changelog, func(a int, b int) bool {
		return changelog[a].Date.After(changelog[b].Date)
	})

	sort.SliceStable(bugs, func(a int, b int) bool {
		return bugs[a].File+":"+bugs[a].Symbol < bugs[b].File+":"+bugs[b].Symbol
	})

	sort.SliceStable(assets, func(a int, b int) bool {
		return assets[a].AssetType+":"+assets[a].Title < assets[b].AssetType+":"+assets[b].Title
	})

	sort.SliceStable(findings, func(a int, b int) bool {
		return findings[a].Severity+":"+findings[a].Title < findings[b].Severity+":"+findings[b].Title
	})

	sections := make([]Section, 0)

	if len(changelog) > 0 {

		items := make([]Entry, 0, len(changelog))

		for _, entry := range changelog {

			heading := entry.Date.Format("2006-01-02") + " " + entry.Type + " " + entry.File

			if entry.Symbol != "" {
				heading += ":" + entry.Symbol
			}

			items = append(items, Entry{
				ID:     heading,
				Title:  heading,
				Detail: entry.Description,
				Tone:   ToneDefault,
			})

		}

		sections = append(sections, Section{Heading: "CHANGELOG", Entries: items, Spaced: true})

	}

	if len(bugs) > 0 {

		items := make([]Entry, 0, len(bugs))

		for _, bug := range bugs {

			title := bug.File + ":" + bug.Symbol

			items = append(items, Entry{
				ID:     title,
				Title:  title,
				Detail: bug.Description,
				Tone:   ToneError,
			})

		}

		sections = append(sections, Section{Heading: "OPEN BUGS", Entries: items, Spaced: true})

	}

	if len(assets) > 0 {

		items := make([]Entry, 0, len(assets))

		for _, asset := range assets {

			detail := asset.AssetType

			if asset.Endpoint != "" {
				detail += " " + asset.Endpoint
			}

			if asset.Status != "" {
				detail += " (" + asset.Status + ")"
			}

			items = append(items, Entry{
				ID:     asset.Title,
				Title:  asset.Title,
				Detail: detail,
				Tone:   ToneDefault,
			})

		}

		sections = append(sections, Section{Heading: "ASSETS", Entries: items, Spaced: true})

	}

	if len(findings) > 0 {

		items := make([]Entry, 0, len(findings))

		for _, finding := range findings {

			title := finding.Title

			if finding.Severity != "" {
				title = finding.Severity + " " + title
			}

			detail := finding.Endpoint

			if finding.Status != "" {
				detail += " (" + finding.Status + ")"
			}

			items = append(items, Entry{
				ID:     finding.ID,
				Title:  title,
				Detail: detail,
				Status: finding.Status,
				Tone:   ToneError,
			})

		}

		sections = append(sections, Section{Heading: "FINDINGS", Entries: items, Spaced: true})

	}

	if title == "" {
		title = "Session"
	}

	empty := "No changelog or open bugs yet."

	if profile == ProfilePentest {
		empty = "No assets or findings yet."
	}

	return Model{
		Title:    title,
		Sections: sections,
		Empty:    empty,
	}

}
