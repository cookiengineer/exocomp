package processes

import "exocomp/tools/testutil"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import "os"
import "path/filepath"
import "strings"
import "time"
import "testing"

func newTestProcesses(t *testing.T) (*Processes, string) {

	t.Helper()

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "sandbox")

	if err := os.MkdirAll(sandbox, 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	tool := NewProcesses([]string{
		"Start", "List", "Stat", "Logs", "Stop", "Remove",
	}, playground, sandbox, []string{"sh"}, "Peanut Webscanner", utils_capabilities.NewSet())

	return tool, sandbox

}

func processIDFromResult(t *testing.T, result string) string {

	t.Helper()

	start := strings.Index(result, "\"")
	end := strings.LastIndex(result, "\"")

	if start >= 0 && end > start {
		return result[start+1 : end]
	}

	t.Fatalf("Expected a process ID in %q", result)

	return ""

}

func TestProcesses_StartLogsAndStat(t *testing.T) {

	testutil.RequireSandbox(t)

	tool, _ := newTestProcesses(t)

	result, err0 := tool.Start(utils_chat.Arguments{
		"program":   "sh",
		"arguments": []any{"-c", "echo process-start; sleep 1; echo process-done"},
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	id := processIDFromResult(t, result)
	deadline := time.Now().Add(10 * time.Second)

	for time.Now().Before(deadline) == true {

		stat, err1 := tool.Stat(id)

		if err1 != nil {
			t.Fatalf("Expected %v to be nil", err1)
		}

		if strings.Contains(stat, "\"status\": \"finished\"") == true {
			break
		}

		time.Sleep(100 * time.Millisecond)

	}

	logs, err2 := tool.Logs(id, utils_chat.Arguments{"limit": float64(4096)})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(logs, "process-start") == false || strings.Contains(logs, "process-done") == false {
		t.Errorf("Expected both log lines, got %q", logs)
	}

	stat, err3 := tool.Stat(id)

	if err3 != nil {
		t.Fatalf("Expected %v to be nil", err3)
	}

	if strings.Contains(stat, "\"status\": \"finished\"") == false {
		t.Errorf("Expected a finished process, got %q", stat)
	}

}

func TestProcesses_Stop(t *testing.T) {

	testutil.RequireSandbox(t)

	tool, _ := newTestProcesses(t)

	result, err0 := tool.Start(utils_chat.Arguments{
		"program":   "sh",
		"arguments": []any{"-c", "sleep 30"},
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	id := processIDFromResult(t, result)

	_, err1 := tool.Stop(id, utils_chat.Arguments{"force": true})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	stat, err2 := tool.Stat(id)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(stat, "\"status\": \"stopped\"") == false {
		t.Errorf("Expected a stopped process, got %q", stat)
	}

}

func TestProcesses_Remove(t *testing.T) {

	testutil.RequireSandbox(t)

	tool, _ := newTestProcesses(t)

	result, err0 := tool.Start(utils_chat.Arguments{
		"program":   "sh",
		"arguments": []any{"-c", "sleep 30"},
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	id := processIDFromResult(t, result)

	_, err1 := tool.Remove(id)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	_, err2 := tool.Stat(id)

	if err2 == nil {
		t.Errorf("Expected the removed process to be missing")
	}

}
