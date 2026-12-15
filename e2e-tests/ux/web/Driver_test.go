package webux

import "e2e/harness"
import "e2e/ux/cdp"
import "fmt"
import "net"
import "net/http"
import "os"
import "os/exec"
import "path/filepath"
import "testing"
import "time"

var webBinary string
var chromiumBinary string

func TestMain(main *testing.M) {

	root, err := os.MkdirTemp("", "exocomp-ux-web-*")

	if err != nil {

		panic(err)

	}

	repository := filepath.Join(harness.RepositoryRoot(), "..")
	toolchain := filepath.Join(repository, "toolchain")
	build := exec.Command("go", "-C", toolchain, "run", "./build-webapp")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr

	if err := build.Run(); err != nil {

		fmt.Fprintf(os.Stderr, "webux: Cannot build Web app: %s\n", err)
		os.RemoveAll(root)
		os.Exit(1)

	}

	source := filepath.Join(repository, "source")
	webBinary = filepath.Join(root, "exocomp-web")
	build = exec.Command("go", "-C", source, "build", "-o", webBinary, "./cmds/exocomp-web")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr

	if err := build.Run(); err != nil {

		fmt.Fprintf(os.Stderr, "webux: Cannot build exocomp-web: %s\n", err)
		os.RemoveAll(root)
		os.Exit(1)

	}

	chromiumBinary, err = FindChromium()

	if err != nil {

		fmt.Fprintf(os.Stderr, "webux: %s\n", err)
		os.RemoveAll(root)
		os.Exit(1)

	}

	code := main.Run()
	os.RemoveAll(root)
	os.Exit(code)

}

func newScenario() *harness.Scenario {

	return &harness.Scenario{

		Name:      "web-ux",
		Lead:      harness.LeadScenario{Role: "software-lead", User: "hello mock"},
		Variables: make(map[string]string),

		LLM: map[string][]harness.Turn{

			"software-lead": {

				{Content: "Mock reply from the web harness.", DelayMS: 300},
			},
		},
	}

}

func freePort(t *testing.T) string {

	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {

		t.Fatal(err)

	}

	defer listener.Close()
	return fmt.Sprintf("%d", listener.Addr().(*net.TCPAddr).Port)

}

type serverProcess struct {
	cmd  *exec.Cmd
	url  string
	mock *harness.MockLLM
}

func startServer(t *testing.T, scenario *harness.Scenario) *serverProcess {

	t.Helper()
	workspace := t.TempDir()
	home := t.TempDir()
	mock := harness.NewMockLLM(scenario)
	port := freePort(t)
	cmd := exec.Command(
		webBinary,
		"web",
		"--role=software-lead",
		"--model=mock-model",
		"--url="+mock.URL(),
		"--playground="+workspace,
		"--sandbox="+workspace,
	)
	cmd.Env = append(os.Environ(),
		"EXOCOMP_WEB_PORT="+port,
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {

		mock.Close()
		t.Fatal(err)

	}

	process := &serverProcess{cmd: cmd, url: "http://127.0.0.1:" + port + "/", mock: mock}

	t.Cleanup(func() {

		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		mock.Close()

	})

	deadline := time.Now().Add(10 * time.Second)

	for time.Now().Before(deadline) == true {

		response, err := http.Get(process.url)

		if err == nil {

			response.Body.Close()

			if response.StatusCode == 200 {

				return process

			}

		}

		time.Sleep(25 * time.Millisecond)

	}

	t.Fatalf("Web server did not start at %s", process.url)
	return nil

}

func openPage(t *testing.T, process *serverProcess) *Driver {

	t.Helper()
	driver, err := StartChromium(chromiumBinary, 1200, 800)

	if err != nil {

		t.Fatal(err)

	}

	t.Cleanup(driver.Close)

	if err := driver.Page.Navigate(process.url); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('textarea[data-name=\"prompt\"]') !== null", 15*time.Second); err != nil {

		t.Fatal(err)

	}

	_, _ = driver.Page.Eval("document.querySelector('textarea[data-name=\"prompt\"]').focus(); true")

	if err := driver.WaitEval("document.body.innerText.includes('Ctrl+S')", 10*time.Second); err != nil {

		t.Fatal(err)

	}

	return driver

}

func TestCompletionAndFooter(t *testing.T) {

	process := startServer(t, newScenario())
	driver := openPage(t, process)

	if err := driver.Page.InsertText("/files."); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('tool-call').matches(':popover-open') && document.querySelector('tool-call').innerText.includes('files.Read') && document.querySelector('tool-call').innerText.includes('files.Search')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	for step := 0; step < 3; step++ {

		if err := driver.Page.Press(cdp.Key{Key: "ArrowDown", Code: "ArrowDown", KeyCode: 40}); err != nil {

			t.Fatal(err)

		}

	}

	if err := driver.WaitEval("document.querySelector('tool-call li[data-selected=\"true\"] label').innerText === '/files.Search'", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.Page.Press(cdp.Key{Key: "Tab", Code: "Tab", KeyCode: 9}); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('textarea[data-name=\"prompt\"]').value === '/files.Search '", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('tool-call').innerText.includes('path=*') && document.querySelector('tool-call').innerText.includes('query=*')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.Page.Press(cdp.Key{Key: "Escape", Code: "Escape", KeyCode: 27}); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("!document.querySelector('tool-call').matches(':popover-open')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

}

func TestSendMessageThroughMockLLM(t *testing.T) {

	process := startServer(t, newScenario())
	driver := openPage(t, process)

	if err := driver.Page.InsertText("hello mock"); err != nil {

		t.Fatal(err)

	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {

		t.Fatal(err)

	}

	if err := process.mock.WaitForRequests(1, 10*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.body.innerText.includes('Mock reply from the web harness.')", 10*time.Second); err != nil {

		t.Fatal(err)

	}

	if len(process.mock.Requests()) != 1 {

		t.Fatalf("expected one model request, got %d", len(process.mock.Requests()))

	}

}
