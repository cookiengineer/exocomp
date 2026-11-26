package findings

import utils_chat "exocomp/utils/chat"
import utils_findings "exocomp/utils/findings"
import "crypto/sha256"
import "encoding/hex"
import "encoding/json"
import "fmt"
import "os"
import "path/filepath"
import "strings"
import "sync"
import "testing"

func newTestFindings(t *testing.T) (*Findings, string) {

	t.Helper()

	playground, err0 := os.MkdirTemp("/tmp", "exocomp-test-findings-*")

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	sandbox := filepath.Join(playground, "sandbox")

	err1 := os.MkdirAll(sandbox, 0755)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	t.Cleanup(func() {

		if t.Failed() == true {
			t.Logf("Preserving folder %s for debugging.", playground)
		} else {
			os.RemoveAll(playground)
		}

	})

	tool := NewFindings([]string{
		"Add", "BindEvidence", "Export", "Get", "Import", "List", "Report", "Retest", "Search", "Update", "Verify",
	}, playground, sandbox, "Peanut Reproducer")

	return tool, sandbox

}

func addTestFinding(t *testing.T, tool *Findings) string {

	t.Helper()

	result, err := tool.Add(utils_chat.Arguments{
		"title":    "Authentication bypass",
		"severity": "high",
		"endpoint": "https://example.com/admin",
		"cvss":     float64(8.1),
	})

	if err != nil {
		t.Fatalf("Expected %v to be nil, got %s", err, result)
	}

	ids := strings.Split(result, "\"")

	if len(ids) >= 2 {
		return ids[1]
	}

	t.Fatalf("Expected finding ID in %q", result)

	return ""

}

func TestFindings_BindEvidenceFromExocomp(t *testing.T) {

	tool, sandbox := newTestFindings(t)
	id := addTestFinding(t, tool)

	path := filepath.Join(sandbox, ".exocomp", "scans", "evidence.txt")

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if err := os.WriteFile(path, []byte("scanner evidence"), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	result, err0 := tool.BindEvidence(id, utils_chat.Arguments{
		"kind":     "artifact",
		"artifact": ".exocomp/scans/evidence.txt",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	finding, err1 := utils_findings.ReadFinding(tool.Playground, id)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if len(finding.Evidence) != 1 {
		t.Fatalf("Expected one evidence entry, got %d", len(finding.Evidence))
	}

	if strings.HasPrefix(finding.Evidence[0].Artifact, "./.exocomp/evidence/") == false {
		t.Errorf("Expected evidence artifact in .exocomp/evidence, got %q", finding.Evidence[0].Artifact)
	}

}

func TestFindings_AddAndGet(t *testing.T) {

	tool, _ := newTestFindings(t)
	id := addTestFinding(t, tool)

	finding, err0 := utils_findings.ReadFinding(tool.Playground, id)

	if err0 != nil {
		t.Errorf("Expected %v to be nil", err0)
	} else if finding.Title != "Authentication bypass" {
		t.Errorf("Expected finding title, got %q", finding.Title)
	}

	result, err1 := tool.Get(id)

	if err1 != nil {
		t.Errorf("Expected %v to be nil", err1)
	} else if strings.Contains(result, "\"status\": \"candidate\"") == false {
		t.Errorf("Expected candidate status in %s", result)
	}

}

func TestFindings_ListSearchUpdate(t *testing.T) {

	tool, _ := newTestFindings(t)
	id := addTestFinding(t, tool)

	_, err0 := tool.Add(utils_chat.Arguments{
		"title":    "Information disclosure",
		"severity": "low",
		"endpoint": "https://example.com/debug",
	})

	if err0 != nil {
		t.Errorf("Expected %v to be nil", err0)
	}

	result1, err1 := tool.List(utils_chat.Arguments{"severity": "high"})

	if err1 != nil {
		t.Errorf("Expected %v to be nil", err1)
	} else if strings.Contains(result1, "1 findings") == false {
		t.Errorf("Expected one high finding, got %s", result1)
	}

	result2, err2 := tool.Search(utils_chat.Arguments{"query": "debug"})

	if err2 != nil {
		t.Errorf("Expected %v to be nil", err2)
	} else if strings.Contains(result2, "Information disclosure") == false {
		t.Errorf("Expected search to find disclosure, got %s", result2)
	}

	result3, err3 := tool.Update(id, utils_chat.Arguments{"title": "Authentication bypass confirmed"})

	if err3 != nil {
		t.Errorf("Expected %v to be nil", err3)
	} else if strings.Contains(result3, "updated") == false {
		t.Errorf("Expected update confirmation, got %s", result3)
	}

	_, err4 := tool.Update(id, utils_chat.Arguments{"status": "verified"})

	if err4 == nil {
		t.Errorf("Expected status update through findings.Update to fail")
	}

}

func TestFindings_BindEvidenceContent(t *testing.T) {

	tool, _ := newTestFindings(t)
	id := addTestFinding(t, tool)

	result, err0 := tool.BindEvidence(id, utils_chat.Arguments{
		"kind":    "http_response",
		"content": "Authorization: Bearer supersecret\nHTTP/1.1 200 OK",
	})

	if err0 != nil {
		t.Errorf("Expected %v to be nil, got %s", err0, result)
	}

	finding, err1 := utils_findings.ReadFinding(tool.Playground, id)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	} else if len(finding.Evidence) != 1 {
		t.Fatalf("Expected one evidence entry")
	}

	evidence := finding.Evidence[0]

	if strings.Contains(evidence.Content, "supersecret") == true {
		t.Errorf("Expected bearer token to be redacted")
	}

	sum := sha256.Sum256([]byte(evidence.Content))
	expected_hash := hex.EncodeToString(sum[:])

	if evidence.SHA256 != expected_hash {
		t.Errorf("Expected SHA-256 %s, got %s", expected_hash, evidence.SHA256)
	}

	if strings.HasPrefix(evidence.Artifact, "./.exocomp/evidence/") == false {
		t.Errorf("Expected relative evidence artifact path, got %s", evidence.Artifact)
	}

}

func TestFindings_BindEvidenceArtifact(t *testing.T) {

	tool, sandbox := newTestFindings(t)
	id := addTestFinding(t, tool)
	proof_path := filepath.Join(sandbox, "proof_test.go")
	proof := "package findings\n\nfunc TestProof(t *testing.T) {}\n"

	err0 := os.WriteFile(proof_path, []byte(proof), 0644)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	_, err1 := tool.BindEvidence(id, utils_chat.Arguments{
		"kind":     "unit_test",
		"artifact": "./proof_test.go",
	})

	if err1 != nil {
		t.Errorf("Expected %v to be nil", err1)
	}

	finding, err2 := utils_findings.ReadFinding(tool.Playground, id)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	sum := sha256.Sum256([]byte(proof))
	expected_hash := hex.EncodeToString(sum[:])

	if finding.Evidence[0].SHA256 != expected_hash {
		t.Errorf("Expected SHA-256 %s, got %s", expected_hash, finding.Evidence[0].SHA256)
	}

}

func TestFindings_VerifyRequiresEvidence(t *testing.T) {

	tool, _ := newTestFindings(t)
	id := addTestFinding(t, tool)

	_, err0 := tool.Verify(id, utils_chat.Arguments{"proof_basis": "executed_lab"})

	if err0 == nil {
		t.Errorf("Expected verification without evidence to fail")
	}

}

func TestFindings_VerifyRequiresReproduction(t *testing.T) {

	tool, sandbox := newTestFindings(t)
	id := addTestFinding(t, tool)
	proof_path := filepath.Join(sandbox, "proof_test.go")

	err0 := os.WriteFile(proof_path, []byte("package findings\n"), 0644)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	_, err1 := tool.BindEvidence(id, utils_chat.Arguments{
		"kind":     "unit_test",
		"artifact": "./proof_test.go",
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	_, err2 := tool.BindEvidence(id, utils_chat.Arguments{
		"kind":        "test_run",
		"command":     "go test ./findings/fnd_test",
		"exit_code":   0,
		"content":     "PASS",
		"environment": map[string]string{"EXOCOMP_TARGET": "https://example.com"},
	})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	_, err3 := tool.Verify(id, utils_chat.Arguments{
		"proof_basis":          "executed_lab",
		"require_reproduction": true,
	})

	if err3 != nil {
		t.Errorf("Expected %v to be nil, got %s", err3, err3.Error())
	}

	finding, err4 := utils_findings.ReadFinding(tool.Playground, id)

	if err4 != nil {
		t.Fatalf("Expected %v to be nil", err4)
	} else if finding.Status != "verified" {
		t.Errorf("Expected verified status, got %s", finding.Status)
	} else if finding.VerifiedBy != "Peanut Reproducer" {
		t.Errorf("Expected verifier name, got %s", finding.VerifiedBy)
	}

}

func TestFindings_Retest(t *testing.T) {

	tool, _ := newTestFindings(t)
	id := addTestFinding(t, tool)

	_, err0 := tool.BindEvidence(id, utils_chat.Arguments{
		"kind":    "note",
		"content": "Fixed in version 2.0.",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	_, err1 := tool.Retest(id, utils_chat.Arguments{
		"status":          "fixed",
		"counterevidence": "Version 2.0 returns 403.",
	})

	if err1 != nil {
		t.Errorf("Expected %v to be nil", err1)
	}

	finding, err2 := utils_findings.ReadFinding(tool.Playground, id)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	} else if finding.Status != "fixed" {
		t.Errorf("Expected fixed status, got %s", finding.Status)
	}

}

func TestFindings_Report(t *testing.T) {

	tool, _ := newTestFindings(t)
	id := addTestFinding(t, tool)

	_, err0 := tool.BindEvidence(id, utils_chat.Arguments{
		"kind":    "command_output",
		"content": "HTTP/1.1 200 OK",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	result, err1 := tool.Report(utils_chat.Arguments{})

	if err1 != nil {
		t.Errorf("Expected %v to be nil", err1)
	} else if strings.Contains(result, "Authentication bypass") == false {
		t.Errorf("Expected report content, got %s", result)
	} else if strings.Contains(result, ".exocomp") == true {
		t.Errorf("Expected report content not to leak internal state, got %s", result)
	}

	report_path := filepath.Join(tool.Playground, ".exocomp", "findings", "report.md")
	report, err2 := os.ReadFile(report_path)

	if err2 != nil {
		t.Errorf("Expected %v to be nil", err2)
	} else if strings.Contains(string(report), "Authentication bypass") == false {
		t.Errorf("Expected report to contain finding title")
	} else if strings.Contains(string(report), "SHA-256:") == false {
		t.Errorf("Expected report to contain evidence hash")
	}

}

func TestFindings_InvalidID(t *testing.T) {

	tool, _ := newTestFindings(t)

	_, err0 := tool.Get("../index")

	if err0 == nil {
		t.Errorf("Expected invalid ID to be refused")
	}

	_, err1 := tool.BindEvidence("../index", utils_chat.Arguments{
		"kind":    "note",
		"content": "test",
	})

	if err1 == nil {
		t.Errorf("Expected invalid ID to be refused")
	}

}

func TestFindings_SchemaMatchesMethods(t *testing.T) {

	tool, _ := newTestFindings(t)
	schemas := tool.Schemas()

	if len(schemas) != len(tool.Methods) {
		t.Errorf("Expected %d schemas, got %d", len(tool.Methods), len(schemas))
	}

}

func TestFindings_MarshalJSON(t *testing.T) {

	tool, _ := newTestFindings(t)
	addTestFinding(t, tool)

	buffer, err0 := json.Marshal(tool)

	if err0 != nil {
		t.Errorf("Expected %v to be nil", err0)
	} else if strings.Contains(string(buffer), "Authentication bypass") == false {
		t.Errorf("Expected index JSON to contain finding")
	}

}

func TestFindings_AddDeduplicates(t *testing.T) {

	tool, _ := newTestFindings(t)

	first, err0 := tool.Add(utils_chat.Arguments{
		"title":      "SQL injection in product",
		"severity":   "high",
		"vuln_class": "sqli",
		"endpoint":   "https://example.com/product",
		"parameter":  "id",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	second, err1 := tool.Add(utils_chat.Arguments{
		"title":      "SQL injection in product",
		"severity":   "high",
		"vuln_class": "sqli",
		"endpoint":   "https://example.com/product",
		"parameter":  "id",
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if strings.Contains(second, "already exists") == false {
		t.Errorf("Expected a duplicate result, got %q", second)
	}

	first_id := findingIDFromResult(t, first)
	second_id := findingIDFromResult(t, second)

	if first_id != second_id {
		t.Errorf("Expected duplicate ID %q, got %q", first_id, second_id)
	}

	if len(tool.GetContentIdentifiers()) != 1 {
		t.Errorf("Expected one finding, got %d", len(tool.GetContentIdentifiers()))
	}

}

func TestFindings_Merge(t *testing.T) {

	tool, _ := newTestFindings(t)

	primary_result, err0 := tool.Add(utils_chat.Arguments{
		"title":      "SQL injection in product",
		"severity":   "high",
		"vuln_class": "sqli",
		"endpoint":   "https://example.com/product",
		"parameter":  "id",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	duplicate_result, err1 := tool.Add(utils_chat.Arguments{
		"title":      "SQL injection variant",
		"severity":   "critical",
		"vuln_class": "sqli",
		"endpoint":   "https://example.com/other",
		"parameter":  "id",
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	primary_id := findingIDFromResult(t, primary_result)
	duplicate_id := findingIDFromResult(t, duplicate_result)

	_, err2 := tool.BindEvidence(duplicate_id, utils_chat.Arguments{
		"kind":    "command_output",
		"title":   "Merged proof",
		"content": "sqlmap payload returned the admin row",
	})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	_, err3 := tool.Merge(primary_id, []string{duplicate_id})

	if err3 != nil {
		t.Fatalf("Expected %v to be nil", err3)
	}

	if len(tool.GetContentIdentifiers()) != 1 {
		t.Errorf("Expected one finding after merge, got %d", len(tool.GetContentIdentifiers()))
	}

	view, err4 := tool.Get(primary_id)

	if err4 != nil {
		t.Fatalf("Expected %v to be nil", err4)
	}

	if strings.Contains(view, "Merged proof") == false {
		t.Errorf("Expected merged evidence in the primary finding, got %q", view)
	}

	if strings.Contains(view, duplicate_id) == false {
		t.Errorf("Expected merged_from to contain %q, got %q", duplicate_id, view)
	}

}

func TestFindings_Duplicates(t *testing.T) {

	tool, _ := newTestFindings(t)

	first_result, err0 := tool.Add(utils_chat.Arguments{
		"title":      "SQL injection in product",
		"severity":   "high",
		"vuln_class": "sqli",
		"endpoint":   "https://example.com/product",
		"parameter":  "id",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	second_result, err1 := tool.Add(utils_chat.Arguments{
		"title":      "Different finding",
		"severity":   "medium",
		"vuln_class": "xss",
		"endpoint":   "https://example.com/other",
		"parameter":  "q",
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	second_id := findingIDFromResult(t, second_result)

	_, err2 := tool.Update(second_id, utils_chat.Arguments{
		"vuln_class": "sqli",
		"endpoint":   "https://example.com/product",
		"parameter":  "id",
	})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	result, err3 := tool.Duplicates(utils_chat.Arguments{})

	if err3 != nil {
		t.Fatalf("Expected %v to be nil", err3)
	}

	if strings.Contains(result, "1 duplicate groups") == false {
		t.Errorf("Expected one duplicate group, got %q", result)
	}

	findingIDFromResult(t, first_result)

}

func findingIDFromResult(t *testing.T, result string) string {

	t.Helper()

	start := strings.Index(result, "\"")
	end := strings.LastIndex(result, "\"")

	if start >= 0 && end > start {
		return result[start+1 : end]
	}

	t.Fatalf("Expected a finding ID in %q", result)

	return ""

}

func TestFindings_AddConcurrentTools(t *testing.T) {

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "sandbox")

	if err := os.MkdirAll(sandbox, 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	workers := 4
	per_worker := 25
	wait_group := sync.WaitGroup{}

	for worker := 0; worker < workers; worker++ {

		wait_group.Add(1)

		go func(index int) {

			defer wait_group.Done()

			tool := NewFindings([]string{"Add"}, playground, sandbox, "Peanut Webscanner")

			for number := 0; number < per_worker; number++ {

				title := fmt.Sprintf("Concurrent finding %d", index*per_worker+number)

				_, err := tool.Add(utils_chat.Arguments{
					"title":    title,
					"severity": "medium",
				})

				if err != nil {
					t.Errorf("Expected %v to be nil", err)
				}

			}

		}(worker)

	}

	wait_group.Wait()

	reader := NewFindings([]string{"List"}, playground, sandbox, "Peanut Reproducer")
	identifiers := reader.GetContentIdentifiers()

	expected := workers * per_worker

	if len(identifiers) != expected {
		t.Errorf("Expected %d findings, got %d", expected, len(identifiers))
	}

}
