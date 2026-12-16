package tty

import "exocomp/engine"
import "exocomp/schemas"
import "exocomp/tools/humans"
import "exocomp/types"
import "exocomp/ui/tty/components"
import "exocomp/ui/tty/styles"
import "exocomp/utils/chat/commands"
import utils_tty "exocomp/utils/tty"
import "os"
import "os/signal"
import "strings"
import "sync"
import "syscall"
import "time"

type App struct {
	Session        *engine.Session
	Terminal       *utils_tty.Terminal
	Input          *utils_tty.Input
	Screen         *utils_tty.Screen
	Header         *components.Header
	Transcript     *components.Transcript
	AgentSidebar   *components.AgentSidebar
	Sidebar        *components.Sidebar
	Footer         *components.Footer
	Human          components.Dialog
	HumanID        string
	Role           string
	SelectedAgent  string
	status         string
	statusMutex    *sync.Mutex
	started        time.Time
	lastHuman      time.Time
	catalog        *commands.Catalog
	quit           chan struct{}
	quitOnce       *sync.Once
	transcriptRect utils_tty.Rect
}

func NewApp(session *engine.Session) *App {

	catalog := commands.NewCatalog(session.GetToolSchemas())
	selected_agent := ""

	if session != nil && session.Agent != nil {
		selected_agent = session.Agent.Name
	}

	app := &App{
		Session:       session,
		Terminal:      utils_tty.NewTerminal(),
		Header:        components.NewHeader(session),
		Transcript:    components.NewTranscript(),
		AgentSidebar:  components.NewAgentSidebar(session),
		Sidebar:       components.NewSidebar(session),
		Footer:        components.NewFooter(catalog),
		Role:          "user",
		SelectedAgent: selected_agent,
		statusMutex:   &sync.Mutex{},
		started:       time.Now(),
		catalog:       catalog,
		quit:          make(chan struct{}),
		quitOnce:      &sync.Once{},
	}

	app.Header.Selected = selected_agent
	app.AgentSidebar.Selected = selected_agent

	return app

}

func (app *App) Init() {

	_ = app.Run()

}

func (app *App) SetRole(role string) {

	if role == "user" || role == "assistant" {

		app.Role = role
		app.Header.Role = role
		app.Footer.Role = role

	}

}

func (app *App) Destroy() {

	app.stop()
	app.Terminal.Leave()

}

func (app *App) Run() error {

	err0 := app.Terminal.Enter()

	if err0 == nil {

		defer app.Terminal.Leave()

		width, height := app.Terminal.Size()
		app.Screen = utils_tty.NewScreen(app.Terminal, width, height)
		app.Input = utils_tty.NewInput(app.Terminal)

		defer app.Input.Close()

		keys := make(chan utils_tty.Key, 32)

		go func() {

			for {

				key, err := app.Input.Read()

				if err != nil {

					select {

					case keys <- utils_tty.Key{Type: utils_tty.KeyEOF}:
					default:

					}

					return

				}

				keys <- key

			}

		}()

		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
		defer signal.Stop(signals)

		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()

		changes := app.Session.Changes()

		app.render(time.Now())

		for {

			select {

			case key := <-keys:
				app.handleKey(key)
				app.render(time.Now())

			case <-changes:
				app.refresh()
				app.render(time.Now())

			case now := <-ticker.C:
				app.tick(now)
				app.render(now)

			case <-signals:
				app.stop()
				return nil

			case <-app.quit:
				return nil

			}

		}

	} else {
		return err0
	}

}

func (app *App) stop() {

	app.quitOnce.Do(func() {
		close(app.quit)
	})

}

func (app *App) refresh() {

	app.catalog = commands.NewCatalog(app.Session.GetToolSchemas())
	app.Footer.SetCatalog(app.catalog)
	app.ensureSelectedAgent()
	app.AgentSidebar.Refresh(time.Now(), true)
	app.Sidebar.Refresh(time.Now(), true)
	app.Transcript.Invalidate()

}

func (app *App) ensureSelectedAgent() {

	if app.Session == nil {
		return
	}

	agents := app.Session.GetAgents()

	if len(agents) == 0 {
		return
	}

	found := false

	for _, agent := range agents {

		if agent.Name == app.SelectedAgent {

			found = true
			break

		}

	}

	if found == false {

		app.SelectedAgent = agents[0].Name
		app.Header.Selected = app.SelectedAgent
		app.AgentSidebar.Selected = app.SelectedAgent
		app.Transcript.Reset()

	}

}

func (app *App) tick(now time.Time) {

	if app.Screen != nil {

		width, height := app.Terminal.Size()

		if width != app.Screen.Width() || height != app.Screen.Height() {
			app.Screen.Resize(width, height)
		}

	}

	app.AgentSidebar.Refresh(now, false)
	app.Sidebar.Refresh(now, false)

	if app.Human == nil && now.Sub(app.lastHuman) > 300*time.Millisecond {

		app.lastHuman = now
		app.checkHuman()

	}

}

func (app *App) checkHuman() {

	tool := app.Session.GetTool("humans")

	if tool != nil {

		humans_tool, ok := tool.(*humans.Humans)

		if ok == true {

			pending := humans_tool.Snapshot()

			if len(pending) > 0 {

				app.HumanID = pending[0].ID

				if pending[0].Type == "Choose" {
					app.Human = components.NewChoiceDialog(pending[0])
				} else if pending[0].Type == "Permission" {
					app.Human = components.NewPermissionDialog(pending[0])
				} else {
					app.Human = components.NewQuestionDialog(pending[0])
				}

				app.Footer.Focused = false

			}

		}

	}

}

func (app *App) cycleAgent(delta int) {

	if app.Session == nil {
		return
	}

	agents := app.Session.GetAgents()

	if len(agents) == 0 {
		return
	}

	index := -1

	for agent_index, agent := range agents {

		if agent.Name == app.SelectedAgent {

			index = agent_index
			break

		}

	}

	if index == -1 {
		index = 0
	} else {

		index = (index + delta) % len(agents)

		if index < 0 {
			index += len(agents)
		}

	}

	app.selectAgent(agents[index].Name)

}

func (app *App) selectAgent(name string) {

	if name == "" {
		return
	}

	app.SelectedAgent = name
	app.Header.Selected = name
	app.AgentSidebar.Selected = name
	app.Transcript.Reset()
	app.AgentSidebar.Refresh(time.Now(), true)
	app.setStatus("Viewing agent \"" + name + "\".")

}

func (app *App) handleKey(key utils_tty.Key) {

	if key.Type == utils_tty.KeyEOF {

		app.stop()
		return

	}

	if key.Type == utils_tty.KeyMouse {

		if app.Human == nil {
			app.handleMouse(key)
		}

		return

	}

	if app.Human != nil {

		answer, submit, cancel := app.Human.HandleKey(key)

		if submit == true {

			question_id := app.HumanID
			app.Human = nil
			app.HumanID = ""
			app.Footer.Focused = true
			app.setStatus("Answering human question...")

			go func() {

				err := app.Session.AnswerQuestion(question_id, answer)

				if err == nil {
					app.setStatus("")
				} else {
					app.setStatus(err.Error())
				}

			}()

		} else if cancel == true {

			app.Human = nil
			app.Footer.Focused = true

		}

		return

	}

	if key.Type == utils_tty.KeyRune && key.Ctrl == true {

		switch key.Rune {

		case 'q':
			app.stop()
			return

		case 'l':
			app.Screen.Resize(app.Screen.Width(), app.Screen.Height())
			return

		case 'c':

			if strings.TrimSpace(app.Footer.GetText()) != "" {

				app.Footer.Clear()
				return

			}

			app.setStatus("Press Ctrl+Q to quit.")
			return

		case 'y':
			_ = app.Terminal.Copy(app.Footer.GetText())
			app.setStatus("Copied composer through OSC52.")
			return

		}

	}

	switch key.Type {

	case utils_tty.KeyArrowUp:

		if key.Ctrl == true {

			app.cycleAgent(-1)
			return

		} else if key.Alt == true {

			app.Transcript.ScrollBy(1)
			return

		}

	case utils_tty.KeyArrowDown:

		if key.Ctrl == true {

			app.cycleAgent(1)
			return

		} else if key.Alt == true {

			app.Transcript.ScrollBy(-1)
			return

		}

	case utils_tty.KeyHome:

		if key.Ctrl == true {

			app.Transcript.ScrollToTop()
			return

		}

	case utils_tty.KeyEnd:

		if key.Ctrl == true {

			app.Transcript.ScrollToBottom()
			return

		}

	case utils_tty.KeyPageUp:
		app.Transcript.ScrollBy(max(5, app.Screen.Height()/2))
		return

	case utils_tty.KeyPageDown:
		app.Transcript.ScrollBy(-max(5, app.Screen.Height()/2))
		return

	}

	if app.Footer.HandleKey(key) == true {

		text := app.Footer.GetText()

		if strings.TrimSpace(text) == "" {
			return
		}

		app.submit(text)

	}

}

func (app *App) handleMouse(key utils_tty.Key) {

	rect := app.transcriptRect

	if rect.Width <= 0 || rect.Height <= 0 {
		return
	}

	inside := key.MouseX >= rect.X &&
		key.MouseX < rect.X+rect.Width &&
		key.MouseY >= rect.Y &&
		key.MouseY < rect.Y+rect.Height

	if inside == false {
		return
	}

	if key.MouseWheel != 0 {

		app.Transcript.ScrollBy(-key.MouseWheel * 3)
		return

	}

	if key.MouseRelease == true || key.MouseButton != 0 {
		return
	}

	app.Transcript.HandleMouse(key.MouseX, key.MouseY, rect)

}

func (app *App) submit(text string) {

	trimmed := strings.TrimSpace(text)

	if trimmed == "" {
		return
	}

	if strings.HasPrefix(trimmed, "/") == true {

		command, err0 := commands.Resolve(app.catalog, trimmed)

		if err0 == nil {

			app.Footer.Clear()
			app.setStatus("Running " + command.Name + "...")

			go func() {

				err := app.Session.CallTool("", command.Name, command.Method, command.Arguments)

				if err == nil {
					app.setStatus("")
				} else {
					app.setStatus(err.Error())
				}

			}()

			return

		}

		if app.handleBuiltin(trimmed) == true {
			return
		}

		app.setStatus(err0.Error())
		return

	}

	selected_agent := app.SelectedAgent
	lead_name := ""

	if app.Session != nil && app.Session.Agent != nil {
		lead_name = app.Session.Agent.Name
	}

	if selected_agent != "" && selected_agent != lead_name {

		app.Footer.Clear()
		app.setStatus("Sending message to agent \"" + selected_agent + "\"...")

		go func() {

			err := app.Session.SendAgentMessage(selected_agent, trimmed)

			if err == nil {
				app.setStatus("Sent message to agent \"" + selected_agent + "\".")
			} else {
				app.setStatus(err.Error())
			}

		}()

		return

	}

	if app.Session.IsWaiting() == true {

		app.setStatus("Session is busy, waiting for the LLM response.")
		return

	}

	app.Footer.Clear()
	app.setStatus("Waiting for the LLM response...")

	go func() {

		err := app.Session.SendChatRequest(schemas.Message{
			Role:    "user",
			Content: trimmed,
		})

		if err == nil {
			app.setStatus("")
		} else {
			app.setStatus(err.Error())
		}

	}()

}

func (app *App) handleBuiltin(text string) bool {

	parts := strings.Fields(text)

	if len(parts) != 0 {

		switch parts[0] {

		case "/help":
			app.Footer.Clear()
			names := make([]string, 0)

			for _, builtin := range components.Builtins {
				names = append(names, builtin.Name)
			}

			app.setStatus("Commands: " + strings.Join(names, " "))
			return true

		case "/compact":

			app.Footer.Clear()

			if app.Session != nil && app.Session.IsWaiting() == true {

				app.setStatus("Session is busy, waiting for the LLM response.")
				return true

			}

			app.setStatus("Compacting conversation...")

			go func() {

				err := app.Session.Compact()

				if err == nil {

					app.setStatus("Compacted conversation context.")

				} else {

					app.setStatus(err.Error())

				}

			}()

			return true

		case "/clear":
			app.Footer.Clear()
			app.Transcript.Clear()
			app.setStatus("Cleared the transcript view.")
			return true

		case "/copy":
			_ = app.Terminal.Copy(app.Footer.GetText())
			app.Footer.Clear()
			app.setStatus("Copied composer through OSC52.")
			return true

		case "/sidebar":
			app.Footer.Clear()
			app.Sidebar.Toggle()
			return true

		case "/agents":
			app.Footer.Clear()
			app.AgentSidebar.Toggle()
			return true

		case "/quit":
			app.stop()
			return true

		default:
			return false

		}

	} else {
		return false
	}

}

func (app *App) setStatus(value string) {

	app.statusMutex.Lock()
	app.status = value
	app.statusMutex.Unlock()

}

func (app *App) statusValue() string {

	app.statusMutex.Lock()
	value := app.status
	app.statusMutex.Unlock()

	return value

}

func (app *App) render(now time.Time) {

	if app.Screen == nil {
		return
	}

	app.Footer.Status = app.statusValue()

	width := app.Screen.Width()
	height := app.Screen.Height()
	buffer := app.Screen.Buffer()
	buffer.Clear(styles.Background)

	header_height := app.Header.Height(width)
	header_rect := utils_tty.Rect{X: 0, Y: 0, Width: width, Height: min(header_height, height)}
	app.Header.Render(buffer, header_rect, now.Sub(app.started))

	agent_sidebar_width := 0

	if app.AgentSidebar.IsVisible(width) == true {
		agent_sidebar_width = app.AgentSidebar.Width(width)
	}

	sidebar_width := 0

	if app.Sidebar.IsVisible(width) == true {
		sidebar_width = app.Sidebar.Width(width)
	}

	main_width := max(1, width-agent_sidebar_width-sidebar_width)
	footer_height := min(app.Footer.Height(main_width), max(1, height-header_rect.Height))
	content_height := max(0, height-header_rect.Height-footer_height)

	transcript_rect := utils_tty.Rect{
		X:      agent_sidebar_width,
		Y:      header_rect.Height,
		Width:  main_width,
		Height: content_height,
	}

	if app.Session != nil {

		messages, waiting := app.Session.GetAgentMessages(app.SelectedAgent)
		app.Transcript.SetMessages(messages, waiting)

	}

	app.transcriptRect = transcript_rect
	app.Transcript.Render(buffer, transcript_rect, now.Sub(app.started))

	footer_rect := utils_tty.Rect{
		X:      agent_sidebar_width,
		Y:      header_rect.Height + content_height,
		Width:  main_width,
		Height: footer_height,
	}
	app.Footer.Render(buffer, footer_rect, now.Sub(app.started))

	if agent_sidebar_width > 0 {

		agent_sidebar_rect := utils_tty.Rect{
			X:      0,
			Y:      header_rect.Height,
			Width:  agent_sidebar_width,
			Height: max(0, height-header_rect.Height),
		}
		app.AgentSidebar.Render(buffer, agent_sidebar_rect, now.Sub(app.started))

	}

	if sidebar_width > 0 {

		sidebar_rect := utils_tty.Rect{
			X:      width - sidebar_width,
			Y:      header_rect.Height,
			Width:  sidebar_width,
			Height: max(0, height-header_rect.Height),
		}
		app.Sidebar.Render(buffer, sidebar_rect, now.Sub(app.started))

	}

	if app.Human != nil {

		dialog_width := app.Human.Width(width)
		dialog_height := min(app.Human.Height(dialog_width), max(4, height-2))
		dialog_rect := utils_tty.Rect{
			X:      max(0, (width-dialog_width)/2),
			Y:      max(0, (height-dialog_height)/2),
			Width:  dialog_width,
			Height: dialog_height,
		}

		app.Human.Render(buffer, dialog_rect, now.Sub(app.started))

		cursor_x, cursor_y, cursor_visible := app.Human.GetCursor()

		if cursor_visible == true {
			app.Screen.SetCursor(cursor_x, cursor_y, true)
		} else {
			app.Screen.SetCursor(0, 0, false)
		}

	} else {

		cursor_x, cursor_y, cursor_visible := app.Footer.GetCursor()

		if cursor_visible == true {
			app.Screen.SetCursor(cursor_x, cursor_y, true)
		} else {
			app.Screen.SetCursor(0, 0, false)
		}

	}

	_ = app.Screen.Flush()

}

func (app *App) SessionAgent() *types.Agent {

	if app.Session != nil {
		return app.Session.Agent
	} else {
		return nil
	}

}
