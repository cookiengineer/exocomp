package harness

type Turn struct {
	DelayMS   int            `json:"delay_ms"`
	Content   string         `json:"content"`
	ToolCalls []ToolCallSpec `json:"tool_calls"`
}
