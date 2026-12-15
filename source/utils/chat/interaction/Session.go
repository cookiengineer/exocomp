package interaction

import "strings"

// Session owns completion selection and dismissal. The text itself remains
// owned by the native editor, which supplies snapshots and applies edits.
type Session struct {
	tools     []Tool
	text      string
	cursor    int
	items     []Item
	selected  int
	dismissed bool
	known     bool
}

func NewSession(tools []Tool) *Session {

	copied := make([]Tool, len(tools))
	copy(copied, tools)

	return &Session{
		tools: copied,
		items: make([]Item, 0),
		known: false,
	}

}

func (session *Session) SetTools(tools []Tool) {

	copied := make([]Tool, len(tools))
	copy(copied, tools)
	session.tools = copied

	if session.known == true {
		session.recompute()
	}

}

func (session *Session) Observe(snapshot Snapshot) {

	cursor := snapshot.Cursor

	if cursor < 0 || cursor > len([]rune(snapshot.Text)) {
		cursor = len([]rune(snapshot.Text))
	}

	changed := session.known == false || snapshot.Text != session.text || cursor != session.cursor
	session.text = snapshot.Text
	session.cursor = cursor
	session.known = true

	if changed == true {

		session.dismissed = false
		session.recompute()

	}

}

func (session *Session) recompute() {

	previous := ""

	if session.selected >= 0 && session.selected < len(session.items) {
		previous = session.items[session.selected].Kind + "\x00" + session.items[session.selected].Value
	}

	items := Complete(session.tools, session.text)

	if session.dismissed == true {
		items = []Item{}
	}

	session.items = items
	session.selected = 0

	for index, item := range items {

		if item.Kind+"\x00"+item.Value == previous {

			session.selected = index
			break

		}

	}

	if session.selected >= len(items) {
		session.selected = 0
	}

}

func (session *Session) Model() Model {

	items := make([]Item, len(session.items))
	copy(items, session.items)

	return Model{
		Visible:  session.dismissed == false && len(items) > 0,
		Items:    items,
		Selected: session.selected,
	}

}

func (session *Session) Move(delta int) {

	if len(session.items) == 0 {
		return
	}

	count := len(session.items)
	session.selected = (session.selected + delta + count) % count

}

func (session *Session) Dismiss() {

	session.dismissed = true
	session.selected = 0

}

func (session *Session) Selected() (Item, bool) {

	if session.dismissed == false && session.selected >= 0 && session.selected < len(session.items) {
		return session.items[session.selected], true
	} else {
		return Item{}, false
	}

}

// Accept edits the current completion into the text at the caret. It returns
// false when no completion is open; the editor then keeps its original state.
func (session *Session) Accept() (Edit, bool) {

	item, ok := session.Selected()

	if ok == true {

		runes := []rune(session.text)

		if item.Kind == "tool" || item.Kind == "command" {

			replacement := "/" + item.Value + " "

			if item.Kind == "command" {

				if strings.HasPrefix(item.Value, "/") == true {
					replacement = item.Value + " "
				} else {
					replacement = "/" + item.Value + " "
				}

			}

			edit := Edit{
				Start:  0,
				End:    len(runes),
				Text:   replacement,
				Cursor: len([]rune(replacement)),
			}

			session.applyEdit(edit)
			return edit, true

		}

		insert := item.Value + "="
		prefix := string(runes[0:session.cursor])

		if prefix != "" && strings.HasSuffix(prefix, " ") == false && strings.HasSuffix(prefix, "\t") == false && strings.HasSuffix(prefix, "\n") == false {
			insert = " " + insert
		}

		edit := Edit{
			Start:  session.cursor,
			End:    session.cursor,
			Text:   insert,
			Cursor: session.cursor + len([]rune(insert)),
		}

		session.applyEdit(edit)
		return edit, true

	} else {
		return Edit{}, false
	}

}

func (session *Session) applyEdit(edit Edit) {

	runes := []rune(session.text)
	before := string(runes[0:edit.Start])
	after := string(runes[edit.End:])
	session.text = before + edit.Text + after
	session.cursor = edit.Cursor
	session.dismissed = false
	session.recompute()

}

func (session *Session) Text() string {
	return session.text
}
