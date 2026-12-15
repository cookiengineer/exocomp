//go:build wasm

package components

import "exocomp/utils/chat/interaction"
import std_html "html"
import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

// ToolCall renders completion rows supplied by the shared interaction session.
// Matching, ordering, selection and acceptance belong to that session.
type ToolCall struct {
	Component *components.Component  `json:"component"`
	Content   []interfaces.Component `json:"content"`
	Model     interaction.Model      `json:"-"`
	list      *dom.Element           `json:"-"`
}

func NewToolCall() ToolCall {

	element := dom.GetDocument().CreateElement("tool-call")
	component := components.NewComponent(element)

	return ToolCall{
		Component: &component,
		Content:   make([]interfaces.Component, 0),
	}

}

func (popover *ToolCall) SetModel(model interaction.Model) {

	popover.Model = model
	popover.Render()

}

func (popover *ToolCall) IsVisible() bool {

	if popover.Component.Element == nil || popover.Component.Element.Value == nil {
		return false
	} else {
		return popover.Component.Element.Value.Call("matches", ":popover-open").Bool()
	}

}

func (popover *ToolCall) Show() {

	if popover.Component.Element != nil && popover.Component.Element.Value != nil {
		popover.Component.Element.Value.Call("showPopover")
	}

}

func (popover *ToolCall) Hide() {

	if popover.Component.Element != nil && popover.Component.Element.Value != nil {
		popover.Component.Element.Value.Call("hidePopover")
	}

}

func (popover *ToolCall) Disable() bool {
	return false
}

func (popover *ToolCall) Enable() bool {
	return false
}

func (popover *ToolCall) SetScheduler(scheduler interfaces.Scheduler) {

	if popover.Component != nil {
		popover.Component.SetScheduler(scheduler)
	}

}

func (popover *ToolCall) Mount() bool {

	if popover.Component.Element != nil {

		popover.Component.Element.SetAttribute("popover", "")
		popover.Component.Element.SetAttribute("role", "listbox")
		popover.list = popover.Component.Element.QuerySelector("ul[data-name=\"suggestions\"]")

		if popover.list != nil {
			popover.list.SetAttribute("role", "presentation")
		}

		return true

	}

	return false

}

func (popover *ToolCall) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && popover.Component.Element != nil && utils.MatchesQuery(popover.Component.Element, selectors[0]) == true {
		return popover
	} else {
		return nil
	}

}

func (popover *ToolCall) Render() *dom.Element {

	if popover.Component.Element != nil {

		popover.Component.Element.SetAttribute("popover", "")

		if popover.list != nil {

			rows := make([]string, 0, len(popover.Model.Items))

			if popover.Model.Visible == true {

				for index, item := range popover.Model.Items {

					selected := "false"

					if index == popover.Model.Selected {
						selected = "true"
					}

					rows = append(rows, "<li role=\"option\" aria-selected=\""+selected+"\" data-selected=\""+selected+"\"><label>"+std_html.EscapeString(item.Label())+"</label><span>"+std_html.EscapeString(item.DescriptionLine())+"</span></li>")

				}

			}

			popover.list.SetInnerHTML(strings.Join(rows, ""))

		}

		if popover.Model.Visible == true {

			if popover.IsVisible() == false {
				popover.Show()
			}

		} else {

			if popover.IsVisible() == true {
				popover.Hide()
			}

		}

	}

	return popover.Component.Element

}

func (popover *ToolCall) String() string {

	html := "<tool-call>"

	if popover.Component.Element != nil {
		html += popover.Component.Element.InnerHTML
	}

	html += "</tool-call>"

	return html

}

func (popover *ToolCall) Unmount() bool {

	return true

}
