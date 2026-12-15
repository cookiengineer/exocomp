//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToFactsSidebar(element *dom.Element) *FactsSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search facts ..."
	}

	return &FactsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Kind:        "all",
		Confidence:  "all",
		Confirmed:   "all",
	}

}
