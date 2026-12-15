//go:build wasm

package controllers

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/layout"

type detailDialog struct {
	view            interfaces.View
	name            string
	dialog          *layout.Dialog
	element         *dom.Element
	click_listener  *dom.EventListener
	cancel_listener *dom.EventListener
}

func newDetailDialog(view interfaces.View, name string) *detailDialog {

	result := &detailDialog{
		view: view,
		name: name,
	}

	if view != nil {

		if component := view.Query("section > dialog[data-name=\"" + name + "\"]"); component != nil {

			dialog, ok := components.UnwrapComponent[*layout.Dialog](component)

			if ok == true && dialog != nil {

				// NOTE: layout.Dialog removes the open attribute on close, which
				// conflicts with native showModal/close top-layer handling.
				dialog.Component.RemoveEventListener("click", nil)

				result.dialog = dialog
				result.element = dialog.Component.Element

			}

		}

	}

	return result

}

func (dialog *detailDialog) Attach() {

	if dialog.element == nil {
		return
	}

	dialog.click_listener = dom.ToEventListener(func(event *dom.Event) {

		if event.Target == nil || event.Target.Value == nil {
			return
		}

		target := event.Target.Value.Call("closest", "[data-action=\"close\"]")

		if target.IsNull() == false && target.IsUndefined() == false {
			dialog.Hide()
		}

	})

	dialog.cancel_listener = dom.ToEventListener(func(event *dom.Event) {
		dialog.Hide()
	})

	dialog.element.AddEventListener(dom.EventType("click"), dialog.click_listener)
	dialog.element.AddEventListener(dom.EventType("cancel"), dialog.cancel_listener)

}

func (dialog *detailDialog) Detach() {

	if dialog.element != nil {

		if dialog.click_listener != nil {

			dialog.element.RemoveEventListener(dom.EventType("click"), dialog.click_listener)
			dialog.click_listener = nil

		}

		if dialog.cancel_listener != nil {

			dialog.element.RemoveEventListener(dom.EventType("cancel"), dialog.cancel_listener)
			dialog.cancel_listener = nil

		}

	}

}

func (dialog *detailDialog) Show(title string, body string) {

	if dialog.element == nil {
		return
	}

	if heading := dialog.element.QuerySelector("h3"); heading != nil {
		heading.SetTextContent(title)
	}

	if content := dialog.element.QuerySelector("div[data-name=\"detail\"]"); content != nil {
		content.SetInnerHTML(body)
	}

	if dialog.element.HasAttribute("open") == false {
		dialog.element.Value.Call("showModal")
	}

}

func (dialog *detailDialog) Hide() {

	if dialog.element != nil && dialog.element.HasAttribute("open") == true {
		dialog.element.Value.Call("close")
	}

}
