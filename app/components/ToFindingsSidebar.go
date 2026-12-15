//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToFindingsSidebar(element *dom.Element) *FindingsSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search findings ..."
	}

	return &FindingsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Severity:    "all",
		Status:      "all",
		Confidence:  "all",
		Proof:       "all",
	}

}
