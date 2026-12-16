//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToSamplesSidebar(element *dom.Element) *SamplesSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search samples ..."
	}

	return &SamplesSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Format:      "all",
	}

}
