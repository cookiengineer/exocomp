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

				{Content: "Mock reply from the web harness.", DelayMS: 1500},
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
	return startServerRole(t, scenario, "software-lead")

}

func startServerRole(t *testing.T, scenario *harness.Scenario, role string) *serverProcess {

	t.Helper()
	workspace := t.TempDir()
	home := t.TempDir()
	mock := harness.NewMockLLM(scenario)
	port := freePort(t)
	cmd := exec.Command(
		webBinary,
		"web",
		"--role="+role,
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

	if err := driver.WaitEval("document.querySelector('tool-call').getAttribute('data-visible') === 'true' && document.querySelector('tool-call').innerText.includes('files.Read') && document.querySelector('tool-call').innerText.includes('files.Search')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	popover_geometry := `(() => {

		const popover = document.querySelector('tool-call').getBoundingClientRect();
		const footer = document.querySelector('chat-footer').getBoundingClientRect();
		const agent = document.querySelector('aside[data-name="agents"]').getBoundingClientRect();
		const activity = document.querySelector('aside[data-name="activity"]').getBoundingClientRect();
		const messages = document.querySelector('message-list').getBoundingClientRect();
		return popover.bottom <= footer.bottom + 1
			&& popover.top >= footer.top - 1
			&& popover.left >= agent.right - 1
			&& popover.right <= activity.left + 1
			&& footer.left >= agent.right - 1
			&& messages.bottom <= footer.top + 1;

	})()`

	if err := driver.WaitEval(popover_geometry, 5*time.Second); err != nil {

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

	if err := driver.WaitEval("document.querySelector('tool-call').getAttribute('data-visible') !== 'true'", 5*time.Second); err != nil {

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

	if err := driver.WaitEval("document.querySelector('[data-name=\"status\"]').innerText.includes('Agent is working…')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("!document.querySelector('[data-name=\"hints\"]').innerText.includes('Ctrl+S') && document.querySelector('[data-name=\"hints\"]').innerText.includes('Ctrl+↑↓')", 2*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := process.mock.WaitForRequests(1, 10*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.body.innerText.includes('Mock reply from the web harness.')", 10*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('[data-name=\"status\"]').innerText === 'Waiting for your instructions' && document.querySelector('[data-name=\"hints\"]').innerText.includes('Ctrl+S') && document.querySelector('[data-name=\"hints\"]').innerText.includes('/tools')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if len(process.mock.Requests()) != 1 {

		t.Fatalf("expected one model request, got %d", len(process.mock.Requests()))

	}

}

func TestFooterAndSidebarLayout(t *testing.T) {

	process := startServer(t, newScenario())
	driver := openPage(t, process)

	if err := driver.WaitEval("document.querySelector('section[data-name=\"chat\"]').dataset.layout === 'wide'", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('aside[data-name=\"activity\"]').innerText.includes('No changelog or open bugs yet.')", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('aside[data-name=\"agents\"] [data-selected=\"true\"]').innerText.includes('Peanut Hamper')", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('[data-name=\"status\"]').innerText === 'Waiting for your instructions' && document.querySelector('[data-name=\"hints\"]').getBoundingClientRect().left > document.querySelector('[data-name=\"status\"]').getBoundingClientRect().left", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("!document.querySelector('aside[data-name=\"agents\"]').innerText.includes('AGENTS') && document.querySelector('aside[data-name=\"agents\"]').innerText.includes('Agents')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	sidebar_rows := `(() => {

		const aside = document.querySelector('aside[data-name="agents"]');
		const item = aside.querySelector('[data-role="sidebar-item"]');
		const ar = aside.getBoundingClientRect();
		const ir = item.getBoundingClientRect();
		return ir.width > 100
			&& ir.height > 0
			&& ir.left >= ar.left
			&& ir.right <= ar.right
			&& ir.top >= ar.top
			&& ir.bottom <= ar.bottom
			&& getComputedStyle(item).opacity === '1'
			&& getComputedStyle(item).position === 'static';

	})()`

	if err := driver.WaitEval(sidebar_rows, 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('chat-prompt label[data-name=\"usage\"]') === null", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	textarea_width := `(() => {

		const textarea = document.querySelector('textarea[data-name="prompt"]');
		const prompt = document.querySelector('chat-prompt');
		const tr = textarea.getBoundingClientRect();
		const pr = prompt.getBoundingClientRect();
		const style = getComputedStyle(prompt);
		const right_inset = parseFloat(style.paddingRight || '0');
		return Math.abs(tr.right - (pr.right - right_inset)) < 1
			&& tr.width > 100
			&& prompt.scrollWidth <= prompt.clientWidth;

	})()`

	if err := driver.WaitEval(textarea_width, 5*time.Second); err != nil {

		t.Fatal(err)

	}

	styles := `(() => {

		const footer = document.querySelector('chat-footer');
		const agent = document.querySelector('aside[data-name="agents"]');
		const selected = agent.querySelector('[data-selected="true"]');
		const prompt = document.querySelector('textarea[data-name="prompt"]');
		const footer_style = getComputedStyle(footer);
		const agent_style = getComputedStyle(agent);
		const selected_style = getComputedStyle(selected);
		const prompt_style = getComputedStyle(prompt);
		return footer_style.backgroundColor === 'rgb(15, 15, 15)'
			&& footer_style.color === 'rgb(238, 238, 238)'
			&& agent_style.backgroundColor === 'rgb(20, 20, 20)'
			&& selected_style.color === 'rgb(250, 178, 131)'
			&& Number(selected_style.fontWeight) >= 700
			&& prompt_style.borderLeftColor === 'rgb(127, 216, 143)';

	})()`

	if err := driver.WaitEval(styles, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	geometry := `(() => {

		const footer = document.querySelector('chat-footer').getBoundingClientRect();
		const messages = document.querySelector('message-list').getBoundingClientRect();
		const agent = document.querySelector('aside[data-name="agents"]').getBoundingClientRect();
		const activity = document.querySelector('aside[data-name="activity"]').getBoundingClientRect();
		return agent.left === 0
			&& Math.abs(agent.width - 240) < 1
			&& Math.abs(activity.width - 300) < 1
			&& Math.abs(activity.right - innerWidth) < 1
			&& Math.abs(messages.left - 240) < 1
			&& Math.abs(messages.right - (innerWidth - 300)) < 1
			&& Math.abs(footer.left - 240) < 1
			&& Math.abs(footer.right - (innerWidth - 300)) < 1
			&& Math.abs(agent.bottom - innerHeight) < 1
			&& Math.abs(activity.bottom - innerHeight) < 1
			&& messages.bottom <= footer.top + 1;

	})()`

	if err := driver.WaitEval(geometry, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.SetViewport(900, 800); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('section[data-name=\"chat\"]').dataset.layout === 'standard'", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("getComputedStyle(document.querySelector('aside[data-name=\"activity\"]')).display === 'none' && getComputedStyle(document.querySelector('aside[data-name=\"agents\"]')).display === 'block' && Math.abs(document.querySelector('chat-footer').getBoundingClientRect().left - 180) < 1", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.SetViewport(700, 800); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('section[data-name=\"chat\"]').dataset.layout === 'compact'", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("getComputedStyle(document.querySelector('aside[data-name=\"activity\"]')).display === 'none' && getComputedStyle(document.querySelector('aside[data-name=\"agents\"]')).display === 'none' && document.querySelector('chat-footer').getBoundingClientRect().left === 0", 5*time.Second); err != nil {
		t.Fatal(err)
	}

}

func TestSidebarToggles(t *testing.T) {

	process := startServer(t, newScenario())
	driver := openPage(t, process)

	if err := driver.WaitEval("document.querySelector('section[data-name=\"chat\"]').dataset.layout === 'wide'", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.InsertText("/agents"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('section[data-name=\"chat\"]').dataset.agentVisible === undefined && getComputedStyle(document.querySelector('aside[data-name=\"agents\"]')).display === 'none' && document.querySelector('chat-footer').getBoundingClientRect().left === 0", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.InsertText("/sidebar"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("getComputedStyle(document.querySelector('aside[data-name=\"activity\"]')).display === 'none' && document.querySelector('chat-footer').getBoundingClientRect().right === innerWidth", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.InsertText("/agents"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("getComputedStyle(document.querySelector('aside[data-name=\"agents\"]')).display === 'block' && document.querySelector('chat-footer').getBoundingClientRect().left === 240", 5*time.Second); err != nil {
		t.Fatal(err)
	}

}

func TestActivitySidebarRefreshesAfterTool(t *testing.T) {

	process := startServerRole(t, newScenario(), "coder")
	driver := openPage(t, process)

	if err := driver.WaitEval("document.querySelector('section[data-name=\"chat\"]').dataset.layout === 'wide'", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	command := `/changelog.Add path="README.md" symbol="ParityCheck" description="Sidebar refresh parity"`

	if err := driver.Page.InsertText(command); err != nil {

		t.Fatal(err)

	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('aside[data-name=\"activity\"]').innerText.includes('CHANGELOG') && document.querySelector('aside[data-name=\"activity\"]').innerText.includes('README.md:ParityCheck') && document.querySelector('aside[data-name=\"activity\"]').innerText.includes('Sidebar refresh parity')", 10*time.Second); err != nil {

		t.Fatal(err)

	}

}

func TestActivitySidebarFollowsAgentRole(t *testing.T) {

	process := startServerRole(t, newScenario(), "pentest-lead")
	driver := openPage(t, process)

	if err := driver.WaitEval("document.querySelector('section[data-name=\"chat\"]').dataset.layout === 'wide'", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("document.querySelector('aside[data-name=\"activity\"]').innerText.includes('No assets or findings yet.') && !document.querySelector('aside[data-name=\"activity\"]').innerText.includes('No changelog or open bugs yet.')", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("Array.from(document.querySelectorAll('body > header > ul li:not([hidden])')).map(li => li.innerText).join(',') === 'Chat,Agents,Assets,Facts,Findings'", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("Array.from(document.querySelectorAll('body > header > ul li:not([hidden])')).map(li => li.innerText).join(',') === 'Chat,Agents,Assets,Facts,Findings'", 5*time.Second); err != nil {

		t.Fatal(err)

	}

}

func TestHeaderNavigationAndNoHireDialog(t *testing.T) {

	process := startServer(t, newScenario())
	driver := openPage(t, process)

	header := `(() => {

		const title = document.querySelector('body > header label[data-name="title"]').innerText;
		const labels = Array.from(document.querySelectorAll('body > header > ul li:not([hidden])')).map(li => li.innerText);
		const hire = document.querySelector('[data-action="hire-agent"]');
		const dialogs = Array.from(document.querySelectorAll('dialog')).map(d => d.innerText);
		const children = Array.from(document.querySelector('body > header').children).map(el => el.tagName);
		const header = document.querySelector('body > header').getBoundingClientRect();
		const nav = document.querySelector('body > header > ul').getBoundingClientRect();
		const centered = Math.abs(((nav.top + nav.bottom) / 2) - ((header.top + header.bottom) / 2)) < 2;
		return title.startsWith('Agent:')
			&& title.includes('Model:')
			&& title.includes('Sandbox:')
			&& labels.join(',') === 'Chat,Agents,Bugs,Changelog,Requirements'
			&& children.join(',') === 'DIV,UL,DIV'
			&& centered
			&& hire === null
			&& dialogs.some(text => text.includes('Hire Agent')) === false;

	})()`

	if err := driver.WaitEval(header, 5*time.Second); err != nil {

		t.Fatal(err)

	}

}
