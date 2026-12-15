//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"

func ToToolCall(element *dom.Element) *ToolCall {

	component := components.NewComponent(element)

	return &ToolCall{
		Component: &component,
		Content:   make([]interfaces.Component, 0),
	}

}
