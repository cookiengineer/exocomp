//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

type timelineEvents struct {
	on_click *dom.EventListener
}

func newTimelineEvents(component *components.Component) *timelineEvents {

	events := timelineEvents{}

	events.on_click = dom.ToEventListener(func(event *dom.Event) {

		if event.Target == nil || event.Target.Value == nil {
			return
		}

		target := event.Target.Value.Call("closest", "[data-key]")

		if target.IsNull() == false && target.IsUndefined() == false {

			key := target.Get("dataset").Get("key").String()

			if key != "" {
				component.FireEventListeners("select-record", map[string]any{"key": key})
			}

		}

	})

	return &events

}

func (events *timelineEvents) Attach(component *components.Component) {

	if component != nil && component.Element != nil && events.on_click != nil {
		component.Element.AddEventListener(dom.EventType("click"), events.on_click)
	}

}

func (events *timelineEvents) Detach(component *components.Component) {

	if component != nil && component.Element != nil && events.on_click != nil {

		component.Element.RemoveEventListener(dom.EventType("click"), events.on_click)
		events.on_click = nil

	}

}
