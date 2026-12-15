//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"

func ToChatPrompt(element *dom.Element) *ChatPrompt {

	var self ChatPrompt

	component := components.NewComponent(element)

	self.Component = &component
	self.Content = make([]interfaces.Component, 0)

	return &self

}
