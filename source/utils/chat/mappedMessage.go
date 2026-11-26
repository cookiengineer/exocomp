package chat

type mappedMessage struct {
	AssistantIndex int
	ToolCallIndex  int
	ResultIndex    int
	Key            string
	Failed         bool
}
