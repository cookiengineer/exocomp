package harness

type Assertions struct {
	Requirements           []RequirementAssert `json:"requirements"`
	Findings               []string            `json:"findings"`
	LeadRole               string              `json:"lead_role"`
	LeadContains           string              `json:"lead_contains"`
	LeadCompactionContains string              `json:"lead_compaction_contains"`
	LeadTraceContains      []string            `json:"lead_trace_contains"`
	AgentStatus            []AgentStatusAssert `json:"agent_status"`
	TraceContains          map[string][]string `json:"trace_contains"`
	Files                  []FileAssert        `json:"files"`
	MockTools              map[string][]string `json:"mock_tools"`
	MockUser               map[string][]string `json:"mock_user"`
}
