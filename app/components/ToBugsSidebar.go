//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToBugsSidebar(element *dom.Element) *BugsSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search bugs ..."
	}

	return &BugsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Status:      "all",
	}

}
