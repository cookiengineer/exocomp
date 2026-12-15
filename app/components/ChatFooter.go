//go:build wasm

package components

import "exocomp/utils/chat/interaction"
import std_html "html"
import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

type ChatFooter struct {
	Component *components.Component   `json:"component"`
	Content   []interfaces.Component  `json:"content"`
	Model     interaction.FooterModel `json:"-"`
	status    *dom.Element            `json:"-"`
	hints     *dom.Element            `json:"-"`
}

func NewChatFooter() ChatFooter {

	element := dom.GetDocument().CreateElement("chat-footer")
	component := components.NewComponent(element)

	self := ChatFooter{
		Component: &component,
		Content:   make([]interfaces.Component, 0),
	}

	return self

}

func (footer *ChatFooter) SetModel(model interaction.FooterModel) {

	footer.Model = model

	if footer.Component == nil || footer.Component.Element == nil {
		return
	}

	if footer.status == nil {
		footer.status = footer.Component.Element.QuerySelector("[data-name=\"status\"]")
	}

	if footer.hints == nil {
		footer.hints = footer.Component.Element.QuerySelector("[data-name=\"hints\"]")
	}

	if footer.status != nil {
		footer.status.SetInnerHTML(std_html.EscapeString(model.Status))
	}

	if footer.hints != nil {

		parts := make([]string, 0, len(model.Hints))

		for _, hint := range model.Hints {
			parts = append(parts, "<span><kbd>"+std_html.EscapeString(hint.Key)+"</kbd>"+std_html.EscapeString(hint.Label)+"</span>")
		}

		footer.hints.SetInnerHTML(strings.Join(parts, ""))

	}

	if model.Busy == true {
		footer.Component.Element.SetAttribute("data-busy", "true")
	} else {
		footer.Component.Element.RemoveAttribute("data-busy")
	}

}

func (footer *ChatFooter) Disable() bool {

	var is_disabled bool

	for _, content := range footer.Content {
		if content.Disable() == true {
			is_disabled = true
		}
	}

	return is_disabled

}

func (footer *ChatFooter) Enable() bool {

	var is_enabled bool

	for _, content := range footer.Content {
		if content.Enable() == true {
			is_enabled = true
		}
	}

	return is_enabled

}

func (footer *ChatFooter) Invalidate() {
	footer.Component.InvalidateAs(footer)
}

func (footer *ChatFooter) SetScheduler(scheduler interfaces.Scheduler) {

	if footer.Component != nil {
		footer.Component.SetScheduler(scheduler)
	}

	for _, content := range footer.Content {
		content.SetScheduler(scheduler)
	}

}

func (footer *ChatFooter) Mount() bool {

	if footer.Component == nil || footer.Component.Element == nil {
		return false
	} else {

		elements := footer.Component.Element.Children()
		content := make([]interfaces.Component, 0)

		for _, element := range elements {

			switch element.TagName {

			case "CHAT-PROMPT":
				content = append(content, ToChatPrompt(element))

			case "TOOL-CALL":
				content = append(content, ToToolCall(element))

			default:
				tmp := components.NewComponent(element)
				content = append(content, &tmp)

			}

		}

		footer.Content = content

		for _, child := range footer.Content {
			child.Mount()
		}

		return true

	}
}

func (footer *ChatFooter) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) >= 2 {

		if footer.Component.Element != nil {

			if utils.MatchesQuery(footer.Component.Element, selectors[0]) == true {

				tmp_query := utils.JoinQuery(selectors[1:])

				for _, content := range footer.Content {

					tmp_component := content.Query(tmp_query)

					if tmp_component != nil {
						return tmp_component
					}

				}

			}

		}

	} else if len(selectors) == 1 {

		if footer.Component.Element != nil {

			if utils.MatchesQuery(footer.Component.Element, selectors[0]) == true {
				return footer
			}

		}

	}

	return nil

}

func (footer *ChatFooter) Render() *dom.Element {

	if footer.Component.Element != nil {
		components.ReconcileComponents(footer.Component.Element, footer.Content)
	}

	return footer.Component.Element

}

func (footer *ChatFooter) String() string {

	html := "<chat-footer>"

	for _, content := range footer.Content {
		html += content.String()
	}

	html += "</chat-footer>"

	return html

}

func (footer *ChatFooter) Unmount() bool {

	for _, content := range footer.Content {
		content.Unmount()
	}

	return true

}
