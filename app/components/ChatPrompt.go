//go:build wasm

package components

import "exocomp/utils/chat/interaction"
import "fmt"
import std_html "html"
import "strconv"
import "strings"
import "syscall/js"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

// ChatPrompt is the native Web editor of the Chat view. It keeps browser
// editing native and exchanges snapshots and edits with the shared interaction
// session owned by the Chat controller.
type ChatPrompt struct {
	Component *components.Component  `json:"component"`
	Content   []interfaces.Component `json:"content"`
	Value     string                 `json:"value"`
	Usage     string                 `json:"usage"`
	Command   bool                   `json:"command"`
	Disabled  bool                   `json:"disabled"`

	label              *dom.Element `json:"-"`
	textarea           *dom.Element `json:"-"`
	completion_visible bool         `json:"-"`
	composing          bool         `json:"-"`
	internal_edit      bool         `json:"-"`

	on_keydown         *dom.EventListener `json:"-"`
	on_keyup           *dom.EventListener `json:"-"`
	on_input           *dom.EventListener `json:"-"`
	on_click           *dom.EventListener `json:"-"`
	on_composition     *dom.EventListener `json:"-"`
	on_composition_end *dom.EventListener `json:"-"`
}

func NewChatPrompt() ChatPrompt {

	element := dom.GetDocument().CreateElement("chat-prompt")
	component := components.NewComponent(element)

	return ChatPrompt{
		Component: &component,
		Content:   make([]interfaces.Component, 0),
	}

}

func (prompt *ChatPrompt) Disable() bool {

	prompt.Disabled = true

	if prompt.textarea != nil {
		prompt.textarea.SetAttribute("disabled", "")
	}

	return true

}

func (prompt *ChatPrompt) Enable() bool {

	prompt.Disabled = false

	if prompt.textarea != nil {
		prompt.textarea.RemoveAttribute("disabled")
	}

	return true

}

func (prompt *ChatPrompt) Invalidate() {
	prompt.Component.InvalidateAs(prompt)
}

func (prompt *ChatPrompt) SetScheduler(scheduler interfaces.Scheduler) {

	if prompt.Component != nil {
		prompt.Component.SetScheduler(scheduler)
	}

	for _, content := range prompt.Content {
		content.SetScheduler(scheduler)
	}

}

func (prompt *ChatPrompt) Mount() bool {

	if prompt.Component != nil && prompt.Component.Element != nil {

		prompt.Component.InitEvent("action")

		elements := prompt.Component.Element.Children()
		content := make([]interfaces.Component, 0)

		for _, element := range elements {

			switch element.TagName {

			case "LABEL":
				prompt.label = element

			case "TEXTAREA":
				prompt.textarea = element

			}

			tmp := components.NewComponent(element)
			content = append(content, &tmp)

		}

		prompt.Content = content

		for _, child := range prompt.Content {
			child.Mount()
		}

		if prompt.textarea != nil {

			prompt.Disabled = prompt.textarea.HasAttribute("disabled")

			if value := prompt.textarea.Value.Get("value"); value.IsNull() == false && value.IsUndefined() == false {
				prompt.Value = value.String()
			}

			prompt.on_keydown = dom.ToEventListener(func(event *dom.Event) {
				prompt.HandleKeydown(event)
			})
			prompt.textarea.AddEventListener("keydown", prompt.on_keydown)

			prompt.on_keyup = dom.ToEventListener(func(event *dom.Event) {
				prompt.Sync()
			})
			prompt.textarea.AddEventListener("keyup", prompt.on_keyup)

			prompt.on_input = dom.ToEventListener(func(event *dom.Event) {

				prompt.Resize()

				if prompt.composing == false && prompt.internal_edit == false {
					prompt.Sync()
				}

			})
			prompt.textarea.AddEventListener("input", prompt.on_input)

			prompt.on_click = dom.ToEventListener(func(event *dom.Event) {
				prompt.Sync()
			})
			prompt.textarea.AddEventListener("click", prompt.on_click)

			prompt.on_composition = dom.ToEventListener(func(event *dom.Event) {
				prompt.composing = true
			})
			prompt.textarea.AddEventListener("compositionstart", prompt.on_composition)

			prompt.on_composition_end = dom.ToEventListener(func(event *dom.Event) {

				prompt.composing = false
				prompt.Sync()

			})
			prompt.textarea.AddEventListener("compositionend", prompt.on_composition_end)

		}

		if prompt.label != nil {
			prompt.Usage = strings.TrimSpace(prompt.label.TextContent)
		}

		prompt.Resize()
		return true

	} else {
		return false
	}

}

// HandleKeydown intercepts only actions that need shared policy. Printable
// input, deletion, paste and undo remain native browser editing operations.
func (prompt *ChatPrompt) HandleKeydown(event *dom.Event) {

	if event == nil || event.Value.IsNull() || event.Value.IsUndefined() || prompt.composing == true {
		return
	}

	key := event.Value.Get("key").String()
	ctrl := event.Value.Get("ctrlKey").Bool()
	meta := event.Value.Get("metaKey").Bool()

	if ctrl == true && meta == false && key == "s" {

		event.Value.Call("preventDefault")
		prompt.Component.FireEventListeners("action", map[string]any{
			"action":   "submit",
			"value":    prompt.GetValue(),
			"snapshot": prompt.Snapshot(),
		})
		return

	}

	if ctrl == true && meta == false && (key == "ArrowUp" || key == "ArrowDown") && prompt.completion_visible == false {

		event.Value.Call("preventDefault")
		delta := -1

		if key == "ArrowDown" {
			delta = 1
		}

		prompt.Component.FireEventListeners("action", map[string]any{
			"action": "cycle-agent",
			"delta":  delta,
		})
		return

	}

	if event.Value.Get("altKey").Bool() == true && (key == "ArrowUp" || key == "ArrowDown") && prompt.completion_visible == false {

		event.Value.Call("preventDefault")
		delta := -1

		if key == "ArrowDown" {
			delta = 1
		}

		prompt.Component.FireEventListeners("action", map[string]any{
			"action": "scroll",
			"delta":  delta,
		})
		return

	}

	if prompt.completion_visible == false {

		if key == "Tab" {

			event.Value.Call("preventDefault")
			prompt.InsertNative("    ")
			prompt.Sync()

		}

		return

	}

	switch key {

	case "ArrowUp":
		event.Value.Call("preventDefault")
		prompt.Component.FireEventListeners("action", map[string]any{
			"action": "completion-move",
			"delta":  -1,
		})

	case "ArrowDown":
		event.Value.Call("preventDefault")
		prompt.Component.FireEventListeners("action", map[string]any{
			"action": "completion-move",
			"delta":  1,
		})

	case "Tab", "Enter":
		event.Value.Call("preventDefault")
		prompt.Component.FireEventListeners("action", map[string]any{
			"action": "completion-accept",
			"value":  prompt.GetValue(),
		})

	case "Escape":
		event.Value.Call("preventDefault")
		prompt.Component.FireEventListeners("action", map[string]any{
			"action": "completion-dismiss",
		})

	}

}

func (prompt *ChatPrompt) Sync() {

	if prompt.textarea == nil || prompt.composing == true || prompt.internal_edit == true {
		return
	}

	snapshot := prompt.Snapshot()
	prompt.Value = strings.TrimSpace(snapshot.Text)
	prompt.Command = strings.HasPrefix(prompt.Value, "/") == true
	prompt.applyCommandState()

	prompt.Component.FireEventListeners("action", map[string]any{
		"action":   "change",
		"value":    prompt.Value,
		"snapshot": snapshot,
	})

}

func (prompt *ChatPrompt) SetCompletion(model interaction.Model) {
	prompt.completion_visible = model.Visible
}

func (prompt *ChatPrompt) Snapshot() interaction.Snapshot {

	text := prompt.GetRawValue()
	cursor := len([]rune(text))

	if prompt.textarea != nil {

		selection := prompt.textarea.Value.Get("selectionStart")

		if selection.IsNull() == false && selection.IsUndefined() == false {
			cursor = utf16OffsetToRune(text, selection.Int())
		}

	}

	return interaction.Snapshot{Text: text, Cursor: cursor}

}

func (prompt *ChatPrompt) InsertNative(text string) {

	if prompt.textarea == nil {
		return
	}

	prompt.internal_edit = true
	prompt.textarea.Value.Call("focus")

	applied := js.Global().Get("document").Call("execCommand", "insertText", false, text).Bool()

	if applied == false {

		value := prompt.GetRawValue()
		prompt.textarea.Value.Set("value", value+text)

	}

	prompt.Value = prompt.GetRawValue()
	prompt.Command = strings.HasPrefix(prompt.Value, "/") == true
	prompt.internal_edit = false
	prompt.applyCommandState()
	prompt.Resize()

}

// ApplyEdit selects a rune range and performs the edit through Chromium's
// native editing command so the browser keeps its undo stack intact.
func (prompt *ChatPrompt) ApplyEdit(edit interaction.Edit) {

	if prompt.textarea == nil {
		return
	}

	old := prompt.GetRawValue()
	start := runeOffsetToUTF16(old, edit.Start)
	end := runeOffsetToUTF16(old, edit.End)

	prompt.internal_edit = true
	prompt.textarea.Value.Call("focus")
	prompt.textarea.Value.Call("setSelectionRange", start, end)
	applied := js.Global().Get("document").Call("execCommand", "insertText", false, edit.Text).Bool()

	if applied == false {
		prompt.textarea.Value.Call("setRangeText", edit.Text, start, end, "end")
	}

	value := prompt.textarea.Value.Get("value").String()
	cursor := runeOffsetToUTF16(value, edit.Cursor)
	prompt.textarea.Value.Call("setSelectionRange", cursor, cursor)
	prompt.Value = value
	prompt.Command = strings.HasPrefix(value, "/") == true
	prompt.internal_edit = false
	prompt.applyCommandState()
	prompt.Resize()

}

func (prompt *ChatPrompt) GetRawValue() string {

	if prompt.textarea != nil {

		value := prompt.textarea.Value.Get("value")

		if value.IsNull() == false && value.IsUndefined() == false {
			return value.String()
		}

	}

	return prompt.Value

}

func (prompt *ChatPrompt) GetValue() string {
	return strings.TrimSpace(prompt.GetRawValue())
}

func (prompt *ChatPrompt) SetValue(value string) {

	prompt.Value = value
	prompt.Command = strings.HasPrefix(value, "/") == true

	if prompt.textarea != nil {
		prompt.textarea.Value.Set("value", value)
	}

	prompt.applyCommandState()
	prompt.Resize()
	prompt.Invalidate()

}

// Resize grows or shrinks the textarea so that it always fits its content,
// starting at a single line and expanding on wrapped text or newlines.
func (prompt *ChatPrompt) Resize() {

	if prompt.textarea == nil || prompt.textarea.Value == nil {
		return
	}

	style := prompt.textarea.Value.Get("style")
	style.Set("height", "auto")

	scroll_height := prompt.textarea.Value.Get("scrollHeight").Int()
	offset_height := prompt.textarea.Value.Get("offsetHeight").Int()
	client_height := prompt.textarea.Value.Get("clientHeight").Int()
	border := 0

	if offset_height > client_height {
		border = offset_height - client_height
	}

	if scroll_height < 1 {
		scroll_height = 1
	}

	style.Set("height", strconv.Itoa(scroll_height+border)+"px")
	prompt.publishHeight()

}

func (prompt *ChatPrompt) publishHeight() {

	if prompt.Component == nil || prompt.Component.Element == nil {
		return
	}

	parent := prompt.Component.Element.ParentNode()

	if parent == nil || parent.Value == nil {
		return
	}

	height := parent.Value.Get("offsetHeight").Int()

	if height < 1 {
		return
	}

	js.Global().Get("document").Get("documentElement").Get("style").Call(
		"setProperty",
		"--chat-footer-height",
		strconv.Itoa(height)+"px",
	)

}

func (prompt *ChatPrompt) SetUsage(value string, title string) {

	prompt.Usage = value

	if prompt.label != nil {

		if title != "" {
			prompt.label.SetInnerHTML(fmt.Sprintf("<abbr title=\"%s\">%s</abbr>", std_html.EscapeString(title), std_html.EscapeString(value)))
		} else {
			prompt.label.SetInnerHTML(std_html.EscapeString(value))
		}

	}

	prompt.Resize()
	prompt.Invalidate()

}

func (prompt *ChatPrompt) Focus() {

	if prompt.textarea != nil {
		prompt.textarea.Value.Call("focus")
	}

}

func (prompt *ChatPrompt) applyCommandState() {

	if prompt.Component == nil || prompt.Component.Element == nil {
		return
	}

	if prompt.Command == true {
		prompt.Component.Element.SetAttribute("data-command", "true")
	} else {
		prompt.Component.Element.RemoveAttribute("data-command")
	}

}

func (prompt *ChatPrompt) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) >= 2 {

		if prompt.Component.Element != nil && utils.MatchesQuery(prompt.Component.Element, selectors[0]) == true {

			tmp_query := utils.JoinQuery(selectors[1:])

			for _, content := range prompt.Content {
				if tmp_component := content.Query(tmp_query); tmp_component != nil {
					return tmp_component
				}
			}

		}

	} else if len(selectors) == 1 {

		if prompt.Component.Element != nil && utils.MatchesQuery(prompt.Component.Element, selectors[0]) == true {
			return prompt
		}

	}

	return nil

}

func (prompt *ChatPrompt) Render() *dom.Element {

	if prompt.Component.Element != nil {

		prompt.applyCommandState()
		components.ReconcileComponents(prompt.Component.Element, prompt.Content)

	}

	return prompt.Component.Element

}

func (prompt *ChatPrompt) String() string {

	html := "<chat-prompt>"

	for _, content := range prompt.Content {
		html += content.String()
	}

	html += "</chat-prompt>"

	return html

}

func (prompt *ChatPrompt) Unmount() bool {

	if prompt.textarea != nil {

		listeners := []struct {
			name string
			held **dom.EventListener
		}{
			{"keydown", &prompt.on_keydown},
			{"keyup", &prompt.on_keyup},
			{"input", &prompt.on_input},
			{"click", &prompt.on_click},
			{"compositionstart", &prompt.on_composition},
			{"compositionend", &prompt.on_composition_end},
		}

		for _, listener := range listeners {

			if *listener.held != nil {

				prompt.textarea.RemoveEventListener(dom.EventType(listener.name), *listener.held)
				*listener.held = nil

			}

		}

	}

	for _, content := range prompt.Content {
		content.Unmount()
	}

	return true

}
