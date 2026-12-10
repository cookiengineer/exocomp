package harness

import "regexp"

var agentNamePattern = regexp.MustCompile(`(?i)Your\s+name\s+is\s+"([^"]+)"`)
var agentRolePattern = regexp.MustCompile(`(?i)Your\s+own\s+agent\s+role\s+is\s+"([^"]+)"`)
var hirePattern = regexp.MustCompile(`agents\.Hire: Agent "([^"]+)" hired`)
var questionIDPattern = regexp.MustCompile(`QuestionID: "([^"]+)"`)
var questionTextPattern = regexp.MustCompile(`Question: (.*)$`)
var questionCapabilitiesPattern = regexp.MustCompile(`Capabilities: (\[.*\])`)
var findingPattern = regexp.MustCompile(`findings\.Add: Finding "([^"]+)"`)
