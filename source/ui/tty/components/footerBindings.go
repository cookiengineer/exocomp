package components

import "exocomp/utils/chat/interaction"

var ttyFooterKeys = map[interaction.Action]string{
	interaction.ActionAgents: "Ctrl+↑↓",
	interaction.ActionScroll: "Alt+↑↓",
	interaction.ActionSend:   "Ctrl+S",
	interaction.ActionTools:  "/",
	interaction.ActionQuit:   "Ctrl+Q",
}

func footerBindings(status string) []footerBinding {

	model := interaction.Footer(status, ttyFooterKeys)

	result := make([]footerBinding, 0, len(model.Hints))

	for _, hint := range model.Hints {
		result = append(result, footerBinding{Key: hint.Key, Label: hint.Label})
	}

	return result

}
