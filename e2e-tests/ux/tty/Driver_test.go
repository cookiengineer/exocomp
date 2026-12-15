package ttyux

import "e2e/harness"
import "fmt"
import "os"
import "os/exec"
import "path/filepath"
import "testing"
import "time"

var terminalBinary string

func TestMain(main *testing.M) {

	root, err := os.MkdirTemp("", "exocomp-ux-tty-*")

	if err != nil {

		panic(err)

	}

	source := filepath.Join(harness.RepositoryRoot(), "..", "source")
	terminalBinary = filepath.Join(root, "exocomp")
	cmd := exec.Command("go", "build", "-o", terminalBinary, "./cmds/exocomp")
	cmd.Dir = source
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {

		fmt.Fprintf(os.Stderr, "ttyux: Cannot build exocomp: %s\n", err)
		os.RemoveAll(root)
		os.Exit(1)

	}

	code := main.Run()
	os.RemoveAll(root)
	os.Exit(code)

}

func newScenario() *harness.Scenario {

	return &harness.Scenario{

		Name:      "tty-ux",
		Lead:      harness.LeadScenario{Role: "software-lead", User: "hello mock"},
		Variables: make(map[string]string),

		LLM: map[string][]harness.Turn{

			"software-lead": {

				{Content: "Mock reply from the terminal harness."},
			},
		},
	}

}

func startTerminal(t *testing.T, mock *harness.MockLLM) *Driver {

	t.Helper()
	return startTerminalWithSize(t, mock, 120, 32)

}

func startTerminalWithSize(t *testing.T, mock *harness.MockLLM, width int, height int) *Driver {

	t.Helper()
	return startTerminalRole(t, mock, "software-lead", width, height)

}

func startTerminalRole(t *testing.T, mock *harness.MockLLM, role string, width int, height int) *Driver {

	t.Helper()

	workspace := t.TempDir()
	home := t.TempDir()

	driver, err := Start(
		terminalBinary,

		[]string{

			"terminal",
			"--role=" + role,
			"--model=mock-model",
			"--url=" + mock.URL(),
			"--playground=" + workspace,
			"--sandbox=" + workspace,
		},

		[]string{

			"HOME=" + home,
			"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
			"TERM=xterm-256color",
			"LANG=C.UTF-8",
		},
		width,
		height,
	)

	if err != nil {

		t.Fatal(err)

	}

	t.Cleanup(driver.Close)

	if err := driver.WaitText("Ctrl+S", 15*time.Second); err != nil {

		t.Fatal(err)

	}

	return driver

}

func TestCompletionAndFooter(t *testing.T) {

	mock := harness.NewMockLLM(newScenario())
	t.Cleanup(mock.Close)
	driver := startTerminal(t, mock)

	if err := driver.Type("/files."); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitText("files.Read", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitText("files.Search", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitText("Ctrl+S", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	for step := 0; step < 3; step++ {

		if err := driver.Press("down"); err != nil {

			t.Fatal(err)

		}

	}

	if err := driver.Press("tab"); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitText("/files.Search ", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitText("path=*", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitText("query=*", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.Press("escape"); err != nil {

		t.Fatal(err)

	}

	if strings := driver.Screen.Text(); len(strings) == 0 {

		t.Fatal("expected terminal output")

	}

}

func TestSendMessageThroughMockLLM(t *testing.T) {

	mock := harness.NewMockLLM(newScenario())
	t.Cleanup(mock.Close)
	driver := startTerminal(t, mock)

	if err := driver.Type("hello mock"); err != nil {

		t.Fatal(err)

	}

	if err := driver.Press("ctrl+s"); err != nil {

		t.Fatal(err)

	}

	if err := mock.WaitForRequests(1, 10*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitText("Mock reply from the terminal harness.", 10*time.Second); err != nil {

		t.Fatal(err)

	}

	requests := mock.Requests()

	if len(requests) != 1 {

		t.Fatalf("expected one model request, got %d", len(requests))

	}

}

func TestFooterAndSidebarLayout(t *testing.T) {

	mock := harness.NewMockLLM(newScenario())
	t.Cleanup(mock.Close)
	driver := startTerminalWithSize(t, mock, 160, 40)

	if err := driver.WaitText("Agents", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitText("Activity", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitText("No changelog or open bugs yet.", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitText("Ctrl+S", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Type("/agents"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Press("ctrl+s"); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitNoText("Agents", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitText("No changelog or open bugs yet.", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Type("/sidebar"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Press("ctrl+s"); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitNoText("No changelog or open bugs yet.", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Resize(90, 40); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitText("Ctrl+S", 5*time.Second); err != nil {
		t.Fatal(err)
	}

}

func TestSidebarsCollapseByLayoutClass(t *testing.T) {

	mock := harness.NewMockLLM(newScenario())
	t.Cleanup(mock.Close)
	driver := startTerminalWithSize(t, mock, 160, 40)

	if err := driver.WaitText("Agents", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitText("No changelog or open bugs yet.", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Resize(110, 40); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitNoText("No changelog or open bugs yet.", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Resize(90, 40); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitNoText("Agents", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitText("Ctrl+S", 5*time.Second); err != nil {
		t.Fatal(err)
	}

}

func TestPentestActivitySidebar(t *testing.T) {

	mock := harness.NewMockLLM(newScenario())
	t.Cleanup(mock.Close)
	driver := startTerminalRole(t, mock, "pentest-lead", 160, 40)

	if err := driver.WaitText("No assets or findings yet.", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitNoText("No changelog or open bugs yet.", 2*time.Second); err != nil {

		t.Fatal(err)

	}

}
