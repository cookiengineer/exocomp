//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

type tableEvents struct {
	on_click *dom.EventListener
}

func newTableEvents(component *components.Component) *tableEvents {

	events := tableEvents{}

	events.on_click = dom.ToEventListener(func(event *dom.Event) {

		if event.Target == nil || event.Target.Value == nil {
			return
		}

		row := event.Target.Value.Call("closest", "tr[data-key]")

		if row.IsNull() == false && row.IsUndefined() == false {

			key := row.Get("dataset").Get("key").String()

			if key != "" {
				component.FireEventListeners("select-record", map[string]any{"key": key})
			}

		}

	})

	return &events

}

func (events *tableEvents) Attach(component *components.Component) {

	if component != nil && component.Element != nil && events.on_click != nil {
		component.Element.AddEventListener(dom.EventType("click"), events.on_click)
	}

}

func (events *tableEvents) Detach(component *components.Component) {

	if component != nil && component.Element != nil && events.on_click != nil {

		component.Element.RemoveEventListener(dom.EventType("click"), events.on_click)
		events.on_click = nil

	}

}
