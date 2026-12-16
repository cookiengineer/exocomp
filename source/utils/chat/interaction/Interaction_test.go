package interaction

import "testing"

func testTools() []Tool {
	return []Tool{
		{
			Name:        "files.Read",
			Description: "read a file",
			Parameters: []Parameter{
				{Name: "path", Description: "file path", Type: "string", Required: true},
				{Name: "offset", Description: "line offset", Type: "number"},
			},
		},
		{
			Name:        "files.Search",
			Description: "search files",
			Parameters: []Parameter{
				{Name: "query", Description: "search query", Type: "string", Required: true},
			},
		},
	}
}

func TestComplete(t *testing.T) {

	items := Complete(testTools(), "/files.")

	if len(items) != 2 {
		t.Fatalf("expected 2 tools, got %#v", items)
	}

	if items[0].Value != "files.Read" || items[1].Value != "files.Search" {
		t.Errorf("unexpected order: %#v", items)
	}

	items = Complete(testTools(), "/files.Read ")
	if len(items) != 2 || items[0].Value != "offset" || items[1].Value != "path" {
		t.Errorf("expected unassigned parameters in name order, got %#v", items)
	}

	items = Complete(testTools(), "/files.Read path=README.md ")
	if len(items) != 1 || items[0].Value != "offset" || items[0].Required == true {
		t.Errorf("expected only optional offset, got %#v", items)
	}

	items = Complete(testTools(), "/help")
	if len(items) == 0 || items[len(items)-1].Kind != "command" || items[len(items)-1].Value != "/help" {
		t.Errorf("expected builtin command, got %#v", items)
	}

	items = Complete(testTools(), "/comp")

	found_compact := false

	for _, item := range items {
		if item.Kind == "command" && item.Value == "/compact" {
			found_compact = true
		}
	}

	if found_compact == false {
		t.Errorf("expected /compact builtin completion, got %#v", items)
	}

}

func TestSessionAccept(t *testing.T) {

	session := NewSession(testTools())
	session.Observe(Snapshot{Text: "/fil", Cursor: 4})

	edit, ok := session.Accept()

	if ok == false || edit.Text != "/files.Read " || edit.Start != 0 || edit.End != 4 {
		t.Fatalf("unexpected tool edit: %#v %v", edit, ok)
	}

	model := session.Model()

	if model.Visible == false {
		t.Fatalf("expected parameters after accepting a tool")
	}

	session.Move(1)

	edit, ok = session.Accept()

	if ok == false || edit.Text != "path=" || edit.Cursor != len([]rune("/files.Read path=")) {
		t.Fatalf("unexpected parameter edit: %#v %v", edit, ok)
	}

	model = session.Model()

	if len(model.Items) != 1 || model.Items[0].Value != "offset" {
		t.Errorf("expected assigned parameter to disappear, got %#v", model.Items)
	}

}

func TestSessionDismissUntilTextChanges(t *testing.T) {

	session := NewSession(testTools())
	session.Observe(Snapshot{Text: "/", Cursor: 1})
	session.Dismiss()

	if session.Model().Visible == true {
		t.Fatal("expected dismissed completion to be hidden")
	}

	session.Observe(Snapshot{Text: "/", Cursor: 1})

	if session.Model().Visible == true {
		t.Fatal("expected a repeated snapshot to preserve dismissal")
	}

	session.Observe(Snapshot{Text: "/f", Cursor: 2})

	if session.Model().Visible == false {
		t.Fatal("expected changed text to reopen completion")
	}

}

func TestSessionAcceptUsesCursor(t *testing.T) {

	session := NewSession(testTools())
	session.Observe(Snapshot{Text: "/files.Read ", Cursor: len([]rune("/files.Read "))})

	edit, ok := session.Accept()

	if ok == false || edit.Start != edit.End {
		t.Fatalf("unexpected edit: %#v", edit)
	}

	text := []rune(session.Text())

	if string(text) != "/files.Read offset=" {
		t.Errorf("unexpected text %q", string(text))
	}

}

func TestFooterModel(t *testing.T) {

	all := map[Action]string{
		ActionAgents: "Ctrl+↑↓",
		ActionScroll: "Alt+↑↓",
		ActionSend:   "Ctrl+S",
		ActionTools:  "/",
		ActionQuit:   "Ctrl+Q",
	}

	idle := Footer("", all)

	if idle.Busy == true || len(idle.Hints) != 5 || idle.Hints[2].Action != ActionSend {
		t.Errorf("unexpected idle footer: %#v", idle)
	}

	busy := Footer("Running tool...", all)

	if busy.Busy == false || len(busy.Hints) != 3 {
		t.Errorf("unexpected busy footer: %#v", busy)
	}

	for _, hint := range busy.Hints {
		if hint.Action == ActionSend || hint.Action == ActionTools {
			t.Errorf("busy footer advertised %s", hint.Action)
		}
	}

	web := Footer("", map[Action]string{
		ActionSend:  "Ctrl+S",
		ActionTools: "/",
	})

	if len(web.Hints) != 2 || web.Hints[0].Action != ActionSend || web.Hints[1].Action != ActionTools {
		t.Errorf("expected unsupported actions to be omitted, got %#v", web.Hints)
	}

}
