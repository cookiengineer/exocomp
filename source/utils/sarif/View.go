package sarif

type View struct {
	RuleID       string   `json:"rule_id"`
	ToolName     string   `json:"tool_name"`
	Level        string   `json:"level"`
	Message      string   `json:"message"`
	Title        string   `json:"title"`
	Severity     string   `json:"severity"`
	CVSS         float64  `json:"cvss"`
	CWE          string   `json:"cwe"`
	VulnClass    string   `json:"vuln_class"`
	Endpoint     string   `json:"endpoint"`
	Parameter    string   `json:"parameter"`
	Tags         []string `json:"tags"`
	Fingerprint  string   `json:"fingerprint"`
	Reproduction string   `json:"reproduction"`
	Impact       string   `json:"impact"`
	Evidence     string   `json:"evidence"`
}
