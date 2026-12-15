//go:build wasm

package components

import app_types "exocomp-app/types"
import sidebar_model "exocomp/utils/chat/sidebar"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

// AgentList is a layout component that renders the agents navigation as an
// `<aside>` sidebar so that the Gooey theme's `aside` styles are inherited. It
// fires a `change-agent` event when an agent is clicked, mirroring the old
// frontend `aside > nav[aria-label="agents"]` sidebar.
type AgentList struct {
	Component *components.Component       `json:"component"`
	Active    string                      `json:"active"`
	Agents    map[string]*app_types.Agent `json:"-"`
	Model     sidebar_model.Model         `json:"-"`

	on_click *dom.EventListener `json:"-"`
}

func NewAgentList() AgentList {

	element := dom.GetDocument().CreateElement("aside")
	component := components.NewComponent(element)

	self := AgentList{
		Component: &component,
		Agents:    make(map[string]*app_types.Agent),
	}

	return self

}

func (list *AgentList) SetAgents(active string, agents map[string]*app_types.Agent) {

	list.Active = active

	if agents != nil {
		list.Agents = agents
	}

	items := make([]sidebar_model.Agent, 0, len(list.Agents))

	for name, agent := range list.Agents {

		if agent != nil {
			items = append(items, sidebar_model.Agent{
				Name:   name,
				Role:   agent.Role,
				Status: agent.Status,
				Active: name == active,
			})
		}

	}

	list.SetModel(sidebar_model.BuildAgents(items, active))

}

func (list *AgentList) SetModel(model sidebar_model.Model) {

	list.Model = model
	list.Render()

}

func (list *AgentList) SetSelected(selected string) {

	list.Active = selected
	items := make([]sidebar_model.Agent, 0, len(list.Agents))

	for name, agent := range list.Agents {

		if agent != nil {
			items = append(items, sidebar_model.Agent{
				Name:   name,
				Role:   agent.Role,
				Status: agent.Status,
				Active: name == selected,
			})
		}

	}

	list.SetModel(sidebar_model.BuildAgents(items, selected))

}

func (list *AgentList) Disable() bool {
	return false
}

func (list *AgentList) Enable() bool {
	return false
}

func (list *AgentList) SetScheduler(scheduler interfaces.Scheduler) {

	if list.Component != nil {
		list.Component.SetScheduler(scheduler)
	}

}

func (list *AgentList) Mount() bool {

	if list.Component.Element != nil {

		list.Component.InitEvent("change-agent")

		list.on_click = dom.ToEventListener(func(event *dom.Event) {

			if event.Target == nil {
				return
			}

			name := ""
			item := event.Target.Value.Call("closest", "[data-role=\"sidebar-item\"]")

			if item.IsNull() == false && item.IsUndefined() == false {
				name = item.Get("dataset").Get("id").String()
			}

			if name != "" {
				list.Component.FireEventListeners("change-agent", map[string]any{"name": name})
			}

			event.PreventDefault()
			event.StopPropagation()

		})

		list.Component.Element.AddEventListener(dom.EventType("click"), list.on_click)

		return true

	}

	return false

}

func (list *AgentList) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) >= 2 {

		if list.Component.Element != nil {

			if utils.MatchesQuery(list.Component.Element, selectors[0]) == true {

				tmp_query := utils.JoinQuery(selectors[1:])

				for _, content := range list.Component.Content {

					tmp_component := content.Query(tmp_query)

					if tmp_component != nil {
						return tmp_component
					}

				}

			}

		}

	} else if len(selectors) == 1 {

		if list.Component.Element != nil {

			if utils.MatchesQuery(list.Component.Element, selectors[0]) == true {
				return list
			}

		}

	}

	return nil

}

func (list *AgentList) Render() *dom.Element {

	if list.Component.Element != nil {
		list.Component.Element.SetInnerHTML(renderSidebarModel("agents", list.Model))
	}

	return list.Component.Element

}

func (list *AgentList) String() string {

	html := "<aside>"

	if list.Component.Element != nil {
		html += list.Component.Element.InnerHTML
	}

	html += "</aside>"

	return html

}

func (list *AgentList) Unmount() bool {

	if list.Component.Element != nil {

		if list.on_click != nil {

			list.Component.Element.RemoveEventListener(dom.EventType("click"), list.on_click)
			list.on_click = nil

		}

	}

	return true

}
