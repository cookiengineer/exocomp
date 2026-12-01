package sarif

import "fmt"
import "path/filepath"
import "strings"
import "testing"

func TestViews(t *testing.T) {

	sandbox := t.TempDir()
	source_path := filepath.ToSlash(filepath.Join(sandbox, "main.go"))

	data := fmt.Sprintf(`{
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
			}, {
				"ruleIndex": -1,
				"level": "note"
			}]
		}]
	}`, source_path)

	views, invalid, err0 := ResultViews([]byte(data), sandbox)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if invalid != 1 {
		t.Errorf("Expected one invalid result, got %d", invalid)
	}

	if len(views) != 1 {
		t.Fatalf("Expected one view, got %d", len(views))
	}

	view := views[0]

	if view.Severity != "critical" {
		t.Errorf("Expected critical severity, got %q", view.Severity)
	}

	if view.CWE != "CWE-798" {
		t.Errorf("Expected CWE-798, got %q", view.CWE)
	}

	if view.VulnClass != "hardcoded_secret" {
		t.Errorf("Expected hardcoded_secret, got %q", view.VulnClass)
	}

	if view.Endpoint != "main.go:10:2" {
		t.Errorf("Expected relative endpoint, got %q", view.Endpoint)
	}

	if strings.HasPrefix(view.Parameter, "G101:") == false {
		t.Errorf("Expected fingerprinted parameter, got %q", view.Parameter)
	}

	if strings.Contains(view.Evidence, "main.go:10:2") == false {
		t.Errorf("Expected evidence location, got %q", view.Evidence)
	}

}

func TestViewsMarshalRoundTrip(t *testing.T) {

	views := []View{{
		RuleID:   "G101",
		ToolName: "gosec",
		Title:    "Hardcoded credentials",
		Severity: "critical",
		CWE:      "CWE-798",
		Endpoint: "main.go:10",
	}}

	data, err0 := MarshalViews(views)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	parsed, err1 := UnmarshalViews(data)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if len(parsed) != 1 || parsed[0].RuleID != "G101" {
		t.Errorf("Expected round-tripped view, got %v", parsed)
	}

}
