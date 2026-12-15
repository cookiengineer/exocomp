//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToAgentsSidebar(element *dom.Element) *AgentsSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search agents ..."
	}

	return &AgentsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Status:      "all",
		Zoom:        "fit",
	}

}
