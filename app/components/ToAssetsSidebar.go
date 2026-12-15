//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToAssetsSidebar(element *dom.Element) *AssetsSidebar {

	component := components.NewComponent(element)

	placeholder := element.GetAttribute("data-placeholder")

	if placeholder == "" {
		placeholder = "Search assets ..."
	}

	return &AssetsSidebar{
		Component:   &component,
		Placeholder: placeholder,
		Type:        "all",
		Scope:       "all",
		Tested:      "all",
		Confidence:  "all",
	}

}
