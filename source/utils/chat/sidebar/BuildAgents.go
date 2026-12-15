package sidebar

import "sort"
import "strings"

// BuildAgents creates the shared Agents sidebar model. Agent order is stable
// and does not depend on map iteration in either application engine.
func BuildAgents(agents []Agent, selected string) Model {

	sorted := make([]Agent, len(agents))
	copy(sorted, agents)
	sort.SliceStable(sorted, func(a int, b int) bool {

		if sorted[a].Active != sorted[b].Active {
			return sorted[a].Active
		} else {
			return sorted[a].Name < sorted[b].Name
		}

	})

	entries := make([]Entry, 0, len(sorted))

	for _, agent := range sorted {

		status := strings.TrimSpace(agent.Status)

		if agent.Active == true {

			status = "idle"

			if agent.Waiting == true {
				status = "thinking"
			}

		} else if status == "" {
			status = "unknown"
		}

		tone := ToneDefault

		if agent.Name == selected {
			tone = ToneSelected
		}

		entries = append(entries, Entry{
			ID:       agent.Name,
			Title:    agent.Name,
			Detail:   "(" + agent.Role + ", " + status + ")",
			Status:   status,
			Selected: agent.Name == selected,
			Tone:     tone,
		})

	}

	model := Model{
		Title: "Agents",
		Empty: "No agents yet.",
	}

	if len(entries) > 0 {
		model.Sections = []Section{{Heading: "AGENTS", Entries: entries}}
	}

	return model

}
