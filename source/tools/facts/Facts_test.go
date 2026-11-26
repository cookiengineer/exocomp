package facts

import utils_chat "exocomp/utils/chat"
import "fmt"
import "os"
import "path/filepath"
import "strings"
import "sync"
import "testing"

func newTestFacts(t *testing.T) (*Facts, string) {

	t.Helper()

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "sandbox")

	if err := os.MkdirAll(sandbox, 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	tool := NewFacts([]string{
		"Add", "List", "Get", "Confirm",
	}, playground, sandbox, "Peanut Webscanner")

	return tool, playground

}

func TestFacts_Add(t *testing.T) {

	tool, _ := newTestFacts(t)

	result, err0 := tool.Add(utils_chat.Arguments{
		"summary":  "TCP 445 is filtered from the attack sandbox",
		"detail":   "nmap reports filtered after three retries",
		"evidence": "nmap -p445 192.0.2.10 -> filtered",
		"tags":     []any{"network", "blocked"},
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	if strings.Contains(result, "facts.Add: Fact \"fct_") == false {
		t.Errorf("Expected a fact ID, got %q", result)
	}

}

func TestFacts_AddObservedRequiresEvidence(t *testing.T) {

	tool, _ := newTestFacts(t)

	_, err0 := tool.Add(utils_chat.Arguments{
		"summary":    "The target responds with HTTP 200",
		"confidence": "observed",
	})

	if err0 == nil {
		t.Errorf("Expected observed fact without evidence to fail")
	}

}

func TestFacts_ListKind(t *testing.T) {

	tool, _ := newTestFacts(t)

	_, err0 := tool.Add(utils_chat.Arguments{
		"summary": "TCP 445 is filtered",
		"kind":    "negative",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	_, err1 := tool.Add(utils_chat.Arguments{
		"summary": "Use the staging API for validation",
		"kind":    "constraint",
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	result, err2 := tool.List(utils_chat.Arguments{"kind": "negative"})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(result, "TCP 445 is filtered") == false {
		t.Errorf("Expected the negative fact, got %q", result)
	}

	if strings.Contains(result, "staging API") == true {
		t.Errorf("Expected the constraint to be filtered out, got %q", result)
	}

}

func TestFacts_ListFilters(t *testing.T) {

	tool, _ := newTestFacts(t)

	_, err0 := tool.Add(utils_chat.Arguments{
		"summary":  "WAF normalizes all 200 responses",
		"evidence": "three probes with different payloads returned the same body",
		"tags":     []any{"waf"},
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	_, err1 := tool.Add(utils_chat.Arguments{
		"summary": "No mysql client on the attack host",
		"tags":    []any{"tooling"},
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	result, err2 := tool.List(utils_chat.Arguments{"query": "waf"})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(result, "WAF normalizes") == false {
		t.Errorf("Expected the WAF fact, got %q", result)
	}

	if strings.Contains(result, "mysql client") == true {
		t.Errorf("Expected the mysql fact to be filtered out, got %q", result)
	}

}

func TestFacts_Get(t *testing.T) {

	tool, _ := newTestFacts(t)

	result, err0 := tool.Add(utils_chat.Arguments{
		"summary": "Subdomain takeover candidate",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	id := result[strings.Index(result, "\"")+1 : strings.LastIndex(result, "\"")]

	view, err1 := tool.Get(id)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if strings.Contains(view, "Subdomain takeover candidate") == false {
		t.Errorf("Expected the fact content, got %q", view)
	}

}

func TestFacts_Confirm(t *testing.T) {

	tool, _ := newTestFacts(t)

	result, err0 := tool.Add(utils_chat.Arguments{
		"summary": "SMB signing is not required",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	id := result[strings.Index(result, "\"")+1 : strings.LastIndex(result, "\"")]

	_, err1 := tool.Confirm(id, utils_chat.Arguments{
		"evidence": "nmap smb2-security-mode reports message signing enabled but not required",
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	view, err2 := tool.Get(id)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(view, "\"confidence\": \"observed\"") == false {
		t.Errorf("Expected the fact to be observed, got %q", view)
	}

	if strings.Contains(view, "\"confirmed_by\": \"Peanut Webscanner\"") == false {
		t.Errorf("Expected the confirming agent, got %q", view)
	}

}

func TestFacts_AddConcurrentTools(t *testing.T) {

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

			tool := NewFacts([]string{"Add"}, playground, sandbox, "Peanut Webscanner")

			for number := 0; number < per_worker; number++ {

				summary := fmt.Sprintf("Concurrent fact %d", index*per_worker+number)

				_, err := tool.Add(utils_chat.Arguments{"summary": summary})

				if err != nil {
					t.Errorf("Expected %v to be nil", err)
				}

			}

		}(worker)

	}

	wait_group.Wait()

	reader := NewFacts([]string{"List"}, playground, sandbox, "Peanut Reproducer")
	identifiers := reader.GetContentIdentifiers()

	expected := workers * per_worker

	if len(identifiers) != expected {
		t.Errorf("Expected %d facts, got %d", expected, len(identifiers))
	}

}
