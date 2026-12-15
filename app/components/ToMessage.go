//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToMessage(element *dom.Element) *Message {

	var self Message

	component := components.NewComponent(element)

	self.Component = &component
	self.Role = element.GetAttribute("data-role")
	self.Key = element.GetAttribute("data-key")

	return &self

}
