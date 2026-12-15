//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToChangelogSidebar(element *dom.Element) *ChangelogSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search changelog ..."
	}

	return &ChangelogSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Type:        "all",
	}

}
