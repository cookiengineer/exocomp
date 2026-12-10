package harness

type Scenario struct {
	Name      string            `json:"name"`
	Lead      LeadScenario      `json:"lead"`
	LLM       map[string][]Turn `json:"llm"`
	Humans    []HumanRule       `json:"humans"`
	Variables map[string]string `json:"variables"`
	Assert    Assertions        `json:"assert"`
}
