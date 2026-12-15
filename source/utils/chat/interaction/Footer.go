package interaction

// Footer selects the logical actions for the current state. The adapter
// supplies the physical key for each action it supports; unsupported actions
// are omitted rather than advertised. Key order follows the terminal UI.
func Footer(status string, keys map[Action]string) FooterModel {

	actions := []Action{ActionAgents, ActionScroll, ActionSend, ActionTools, ActionQuit}

	if status != "" {
		actions = []Action{ActionAgents, ActionScroll, ActionQuit}
	}

	hints := make([]Hint, 0, len(actions))

	for _, action := range actions {

		key, ok := keys[action]

		if ok == false || key == "" {
			continue
		}

		hints = append(hints, Hint{
			Action: action,
			Key:    key,
			Label:  actionLabels[action],
		})

	}

	display, busy := Activity(status)

	return FooterModel{
		Status: display,
		Busy:   busy,
		Hints:  hints,
	}

}
