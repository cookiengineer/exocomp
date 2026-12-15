//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToRequirementsSidebar(element *dom.Element) *RequirementsSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search requirements ..."
	}

	return &RequirementsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Type:        "all",
		State:       "all",
	}

}
