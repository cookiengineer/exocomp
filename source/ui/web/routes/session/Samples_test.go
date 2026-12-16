package session

import "exocomp/engine"
import "exocomp/types"
import "encoding/json"
import "net/http"
import "net/http/httptest"
import "os"
import "path/filepath"
import "strings"
import "testing"

func newSamplesRouteTestSession(t *testing.T) *engine.Session {

	t.Helper()

	playground := t.TempDir()
	samples_dir := filepath.Join(playground, ".exocomp", "samples")

	if err := os.MkdirAll(samples_dir, 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	summaries := []types.SampleSummary{
		{
			ID:       "smp_a1b2c3d4",
			SHA256:   strings.Repeat("a", 64),
			Size:     64,
			Filename: "dropper.bin",
			Format:   "elf",
			Family:   "DemoLoader",
			Tags:     []string{"demo"},
		},
	}

	buffer, err0 := json.MarshalIndent(summaries, "", "\t")

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if err1 := os.WriteFile(filepath.Join(samples_dir, "index.json"), buffer, 0600); err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	config := types.NewConfig(
		"Reverser",
		"reverser",
		"test-model",
		"",
		0.0,
		playground,
		playground,
		nil,
		false,
	)

	session := engine.NewSession(&types.Agent{
		Harness: &types.Harness{
			Name:         "reverser",
			AllowedTools: []string{"samples.List"},
		},
		Name:    "Reverser",
		Role:    "reverser",
		Model:   "test-model",
		Sandbox: playground,
	}, config)

	session.InstallTools()

	return session

}

func TestSamplesRouteReturnsSampleSummaries(t *testing.T) {

	session := newSamplesRouteTestSession(t)
	request := httptest.NewRequest(http.MethodGet, "/api/session/samples", nil)
	response := httptest.NewRecorder()

	Samples(session, request, response)

	if response.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d", http.StatusOK, response.Code)
	}

	samples := make([]types.SampleSummary, 0)
	err := json.Unmarshal(response.Body.Bytes(), &samples)

	if err != nil {
		t.Fatalf("Expected valid sample JSON, got %v", err)
	}

	if len(samples) != 1 || samples[0].ID != "smp_a1b2c3d4" || samples[0].Filename != "dropper.bin" {
		t.Errorf("Expected the sample summary in the response")
	}

}
