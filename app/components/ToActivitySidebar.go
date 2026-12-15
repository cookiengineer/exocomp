//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToActivitySidebar(element *dom.Element) *ActivitySidebar {

	component := components.NewComponent(element)
	return &ActivitySidebar{Component: &component}

}
