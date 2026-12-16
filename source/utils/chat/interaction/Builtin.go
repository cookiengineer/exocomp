package interaction

type Builtin struct {
	Name        string
	Description string
}

// Builtins are chat commands handled by the client. They live next to tool
// completion so both interfaces offer the same commands in the same order.
var Builtins = []Builtin{
	{Name: "/help", Description: "show available commands"},
	{Name: "/compact", Description: "compact the conversation context"},
	{Name: "/clear", Description: "clear the transcript view"},
	{Name: "/copy", Description: "copy the composer through OSC52"},
	{Name: "/agents", Description: "toggle the agent sidebar"},
	{Name: "/sidebar", Description: "toggle the changelog/bug sidebar"},
	{Name: "/quit", Description: "exit exocomp"},
}
