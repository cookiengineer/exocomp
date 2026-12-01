package findings

import utils_chat "exocomp/utils/chat"
import utils_findings "exocomp/utils/findings"
import "fmt"
import "path/filepath"
import "strings"
import "testing"

func TestFindings_ImportSarif(t *testing.T) {

	tool, sandbox := newTestFindings(t)

	source_path := filepath.ToSlash(filepath.Join(sandbox, "main.go"))

	content := fmt.Sprintf(`{
		"version": "2.1.0",
		"runs": [{
			"tool": {
				"driver": {
					"name": "gosec",
					"rules": [{
						"id": "G101",
						"name": "hardcoded credentials",
						"shortDescription": {"text": "Hardcoded credentials"},
						"fullDescription": {"text": "Credentials are hardcoded"},
						"properties": {"tags": ["CWE-798"], "security-severity": "9.1"}
					}]
				}
			},
			"results": [{
				"ruleId": "G101",
				"ruleIndex": 0,
				"level": "error",
				"message": {"text": "Potential hardcoded credentials"},
				"locations": [{"physicalLocation": {"artifactLocation": {"uri": "file://%s"}, "region": {"startLine": 10, "startColumn": 2}}}],
				"partialFingerprints": {"primaryLocationLineHash": "abc123"}
			}]
		}]
	}`, source_path)

	path := writeTestArtifact(t, sandbox, content)

	result, err0 := tool.Import(utils_chat.Arguments{"path": path, "format": "sarif"})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	if strings.Contains(result, "Imported 1 candidates") == false {
		t.Fatalf("Expected one imported candidate, got %q", result)
	}

	summaries, err1 := utils_findings.ReadIndex(tool.Playground)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if len(summaries) != 1 {
		t.Fatalf("Expected one finding, got %d", len(summaries))
	}

	finding, err2 := utils_findings.ReadFinding(tool.Playground, summaries[0].ID)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if finding.Severity != "critical" {
		t.Errorf("Expected critical severity, got %q", finding.Severity)
	}

	if finding.CWE != "CWE-798" {
		t.Errorf("Expected CWE-798, got %q", finding.CWE)
	}

	if finding.VulnClass != "hardcoded_secret" {
		t.Errorf("Expected hardcoded_secret, got %q", finding.VulnClass)
	}

	if finding.Endpoint != "main.go:10:2" {
		t.Errorf("Expected relative endpoint, got %q", finding.Endpoint)
	}

	if strings.HasPrefix(finding.Parameter, "G101:") == false {
		t.Errorf("Expected fingerprinted parameter, got %q", finding.Parameter)
	}

	if len(finding.Evidence) != 1 || finding.Evidence[0].Kind != "note" {
		t.Errorf("Expected one note evidence entry, got %v", finding.Evidence)
	}

}

func TestFindings_ImportSarifRedactsSecrets(t *testing.T) {

	tool, sandbox := newTestFindings(t)

	content := `{
		"version": "2.1.0",
		"runs": [{
			"tool": {"driver": {"name": "gitleaks", "rules": [{"id": "aws-key", "name": "AWS key", "properties": {"tags": ["CWE-798"]}}]}},
			"results": [{
				"ruleId": "aws-key",
				"level": "error",
				"message": {"text": "Found AKIAIOSFODNN7EXAMPLE in the repository"},
				"locations": [{"physicalLocation": {"artifactLocation": {"uri": "config.env"}, "region": {"startLine": 1}}}]
			}]
		}]
	}`

	path := writeTestArtifact(t, sandbox, content)

	if _, err0 := tool.Import(utils_chat.Arguments{"path": path, "format": "sarif"}); err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	summaries, err1 := utils_findings.ReadIndex(tool.Playground)

	if err1 != nil || len(summaries) != 1 {
		t.Fatalf("Expected one finding, got %d", len(summaries))
	}

	finding, err2 := utils_findings.ReadFinding(tool.Playground, summaries[0].ID)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	for _, evidence := range finding.Evidence {

		if strings.Contains(evidence.Content, "AKIAIOSFODNN7EXAMPLE") == true {
			t.Errorf("Expected secret to be redacted, got %q", evidence.Content)
		}

	}

}
