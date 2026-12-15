//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

type sidebarEvents struct {
	on_input  *dom.EventListener
	on_change *dom.EventListener
	on_click  *dom.EventListener
}

func newSidebarEvents(component *components.Component) *sidebarEvents {

	events := sidebarEvents{}

	on_filter := dom.ToEventListener(func(event *dom.Event) {

		if event.Target == nil || event.Target.Value == nil {
			return
		}

		name := event.Target.GetAttribute("data-filter")

		if name != "" {

			value := event.Target.Value.Get("value")

			if value.IsNull() == false && value.IsUndefined() == false {
				component.FireEventListeners("change-filter", map[string]any{
					"name":  name,
					"value": value.String(),
				})
			}

		}

	})

	on_click := dom.ToEventListener(func(event *dom.Event) {

		if event.Target == nil || event.Target.Value == nil {
			return
		}

		target := event.Target.Value.Call("closest", "[data-action=\"toggle-collapse\"]")

		if target.IsNull() == false && target.IsUndefined() == false {
			component.FireEventListeners("toggle-collapse", map[string]any{})
		}

	})

	events.on_input = on_filter
	events.on_change = on_filter
	events.on_click = on_click

	return &events

}

func (events *sidebarEvents) Attach(component *components.Component) {

	if component != nil && component.Element != nil {

		if events.on_input != nil {
			component.Element.AddEventListener(dom.EventType("input"), events.on_input)
		}

		if events.on_change != nil {
			component.Element.AddEventListener(dom.EventType("change"), events.on_change)
		}

		if events.on_click != nil {
			component.Element.AddEventListener(dom.EventType("click"), events.on_click)
		}

	}

}

func (events *sidebarEvents) Detach(component *components.Component) {

	if component != nil && component.Element != nil {

		if events.on_input != nil {

			component.Element.RemoveEventListener(dom.EventType("input"), events.on_input)
			events.on_input = nil

		}

		if events.on_change != nil {

			component.Element.RemoveEventListener(dom.EventType("change"), events.on_change)
			events.on_change = nil

		}

		if events.on_click != nil {

			component.Element.RemoveEventListener(dom.EventType("click"), events.on_click)
			events.on_click = nil

		}

	}

}
