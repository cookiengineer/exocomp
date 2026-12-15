package interaction

type Action string

const (
	ActionAgents Action = "agents"
	ActionScroll Action = "scroll"
	ActionSend   Action = "send"
	ActionTools  Action = "tools"
	ActionQuit   Action = "quit"
)

var actionLabels = map[Action]string{
	ActionAgents: "agents",
	ActionScroll: "scroll",
	ActionSend:   "send",
	ActionTools:  "tools",
	ActionQuit:   "quit",
}
