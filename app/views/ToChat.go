//go:build wasm

package views

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/types"

func ToChat(element *dom.Element) *Chat {

	var view Chat

	view.Element = element
	view.Layout = types.LayoutFlow
	view.Content = make([]interfaces.Component, 0)

	view.name = strings.ToLower(element.GetAttribute("data-name"))
	view.label = element.GetAttribute("data-label")
	view.path = strings.ToLower(element.GetAttribute("data-path"))

	return &view

}
