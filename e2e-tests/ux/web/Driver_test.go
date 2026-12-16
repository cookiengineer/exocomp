package webux

import "e2e/harness"
import "e2e/ux/cdp"
import "fmt"
import "net"
import "net/http"
import "os"
import "os/exec"
import "path/filepath"
import "strings"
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

func captureScreenshot(t *testing.T, driver *Driver, name string) {

	t.Helper()

	if err := driver.Screenshot(name); err == nil {
		// Screenshot output is optional unless requested by the environment.
	} else {
		t.Fatal(err)
	}

}

func TestCompletionAndFooter(t *testing.T) {

	process := startServer(t, newScenario())
	driver := openPage(t, process)
	captureScreenshot(t, driver, "completion-closed.png")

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
		const prompt = document.querySelector('chat-prompt').getBoundingClientRect();
		return popover.bottom <= footer.bottom + 1
			&& popover.top >= footer.top - 1
			&& popover.top >= prompt.bottom - 1
			&& popover.left >= agent.right - 1
			&& popover.right <= activity.left + 1
			&& footer.left >= agent.right - 1
			&& messages.bottom <= footer.top + 1;

	})()`

	if err := driver.WaitEval(popover_geometry, 5*time.Second); err != nil {

		t.Fatal(err)

	}

	completion_styles := `(() => {

		const list = document.querySelector('tool-call ul');
		const item = document.querySelector('tool-call li[data-selected="true"]');
		const label = item.querySelector('label');
		const style = getComputedStyle(item);
		const list_style = getComputedStyle(list);
		const label_style = getComputedStyle(label);
		return style.backgroundColor === 'rgb(250, 178, 131)'
			&& style.color === 'rgb(10, 10, 10)'
			&& label_style.color === 'rgb(10, 10, 10)'
			&& Number(style.fontWeight) < 700
			&& list_style.backgroundColor === 'rgb(30, 30, 30)'
			&& Math.abs(item.getBoundingClientRect().height - 20) < 1;

	})()`

	if err := driver.WaitEval(completion_styles, 5*time.Second); err != nil {

		t.Fatal(err)

	}

	captureScreenshot(t, driver, "completion-open.png")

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

func TestTranscriptScrollKeybindings(t *testing.T) {

	scenario := &harness.Scenario{

		Name:      "web-ux-scroll",
		Lead:      harness.LeadScenario{Role: "software-lead", User: "scroll test"},
		Variables: make(map[string]string),

		LLM: map[string][]harness.Turn{

			"software-lead": {

				{Content: strings.Repeat("Transcript line used for scrolling.\n", 80)},
			},
		},
	}

	process := startServer(t, scenario)
	driver := openPage(t, process)

	if err := driver.Page.InsertText("scroll test"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const list = document.querySelector('message-list'); return list.scrollHeight > list.clientHeight + 20 && document.body.innerText.includes('Transcript line used for scrolling.'); })()", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	_, _ = driver.Page.Eval("document.querySelector('message-list').scrollTop = 0; true")

	if err := driver.Page.Press(cdp.Key{Key: "ArrowDown", Code: "ArrowDown", KeyCode: 40, Alt: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('message-list').scrollTop > 0 && window.scrollY === 0", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	scrolled, err := driver.Page.Eval("document.querySelector('message-list').scrollTop")

	if err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.Press(cdp.Key{Key: "ArrowUp", Code: "ArrowUp", KeyCode: 38, Alt: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('message-list').scrollTop < "+scrolled, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.InsertText("/files."); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('tool-call').getAttribute('data-visible') === 'true'", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	_, _ = driver.Page.Eval("document.querySelector('message-list').scrollTop = 0; true")

	if err := driver.Page.Press(cdp.Key{Key: "ArrowDown", Code: "ArrowDown", KeyCode: 40, Alt: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('message-list').scrollTop > 0 && document.querySelector('tool-call li[data-selected=\"true\"] label').innerText === '/files.List'", 5*time.Second); err != nil {
		t.Fatal(err)
	}

}

func TestMessageMarkdownStyling(t *testing.T) {

	scenario := &harness.Scenario{

		Name:      "web-ux-markdown",
		Lead:      harness.LeadScenario{Role: "software-lead", User: "show markdown"},
		Variables: make(map[string]string),

		LLM: map[string][]harness.Turn{

			"software-lead": {

				{
					Content: "## Heading\n\nSome **bold**, *em* and `inline`.\n\n- one\n- two\n\n> quote\n\n```go\nfmt.Println(\"x\")\n```\n\n---",
				},
			},
		},
	}

	process := startServer(t, scenario)
	driver := openPage(t, process)

	if err := driver.Page.InsertText("show markdown"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('message-list h2') !== null", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	markdown_styles := `(() => {

		const article = Array.from(document.querySelectorAll('message-list article')).find(item => item.querySelector('h2'));
		const heading = article.querySelector('h2');
		const strong = article.querySelector('strong');
		const emphasis = article.querySelector('em');
		const inline = article.querySelector(':not(pre) > code');
		const pre = article.querySelector('pre');
		const list = article.querySelector('ul');
		const quote = article.querySelector('blockquote');
		const rule = article.querySelector('hr');
		const heading_style = getComputedStyle(heading);
		const strong_style = getComputedStyle(strong);
		const emphasis_style = getComputedStyle(emphasis);
		const inline_style = getComputedStyle(inline);
		const pre_style = getComputedStyle(pre);
		const list_style = getComputedStyle(list.querySelector('li'), '::before');
		const quote_style = getComputedStyle(quote);
		return heading.tagName === 'H2'
			&& heading_style.fontSize === '16px'
			&& heading_style.lineHeight === '20px'
			&& Number(heading_style.fontWeight) >= 700
			&& heading_style.color === 'rgb(157, 124, 216)'
			&& strong_style.color === 'rgb(245, 167, 66)'
			&& emphasis_style.color === 'rgb(229, 192, 123)'
			&& emphasis_style.fontStyle === 'italic'
			&& inline_style.color === 'rgb(127, 216, 143)'
			&& inline_style.backgroundColor === 'rgb(30, 30, 30)'
			&& inline_style.borderRadius === '0px'
			&& pre_style.backgroundColor === 'rgb(20, 20, 20)'
			&& pre_style.borderRadius === '0px'
			&& parseFloat(pre_style.paddingLeft) > 4
			&& list_style.content.includes('•')
			&& list_style.color === 'rgb(250, 178, 131)'
			&& quote_style.color === 'rgb(229, 192, 123)'
			&& quote_style.borderLeftWidth === '3px'
			&& rule !== null;

	})()`

	if err := driver.WaitEval(markdown_styles, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "message-markdown.png")

}

func TestMessageTableStyling(t *testing.T) {

	scenario := &harness.Scenario{

		Name:      "web-ux-table",
		Lead:      harness.LeadScenario{Role: "software-lead", User: "show table"},
		Variables: make(map[string]string),

		LLM: map[string][]harness.Turn{

			"software-lead": {

				{
					Content: "| Task | Status | Notes |\n|:-----|:------:|------:|\n| Build | ✅ | Complete |\n| Test | ⬜ | Pending |",
				},
			},
		},
	}

	process := startServer(t, scenario)
	driver := openPage(t, process)

	if err := driver.Page.InsertText("show table"); err != nil {
		t.Fatal(err)
	}

	if err := driver.Page.Press(cdp.Key{Key: "s", Code: "KeyS", KeyCode: 83, Ctrl: true}); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('message-list table') !== null", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	table_styles := `(() => {

		const table = document.querySelector('message-list table');
		const headers = table.querySelectorAll('thead th');
		const cells = table.querySelectorAll('tbody td');
		const table_style = getComputedStyle(table);
		const cell_style = getComputedStyle(cells[0]);
		const center_style = getComputedStyle(headers[1]);
		const right_style = getComputedStyle(cells[2]);
		return headers.length === 3
			&& cells.length === 6
			&& headers[0].classList.contains('align-left')
			&& headers[1].classList.contains('align-center')
			&& headers[2].classList.contains('align-right')
			&& cells[1].classList.contains('align-center')
			&& cells[2].classList.contains('align-right')
			&& cell_style.fontSize === '16px'
			&& cell_style.lineHeight === '20px'
			&& cell_style.backgroundColor === 'rgba(0, 0, 0, 0)'
			&& parseFloat(cell_style.paddingLeft) > 4
			&& parseFloat(cell_style.paddingTop) < 2
			&& table_style.borderRadius === '0px'
			&& getComputedStyle(headers[0]).fontWeight >= 700
			&& center_style.textAlign === 'center'
			&& right_style.textAlign === 'right';

	})()`

	if err := driver.WaitEval(table_styles, 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "message-table.png")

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
		const footer_bar = document.querySelector('chat-footer > [data-name="footer-bar"]');
		const messages = document.querySelector('message-list');
		const article = messages.querySelector('article');
		const summary = messages.querySelector('details.message-collapse > summary');
		const agent = document.querySelector('aside[data-name="agents"]');
		const title = agent.querySelector('[data-role="sidebar-title"]');
		const selected = agent.querySelector('[data-selected="true"]');
		const prompt = document.querySelector('textarea[data-name="prompt"]');
		const prompt_pane = document.querySelector('chat-prompt');
		const footer_style = getComputedStyle(footer);
		const footer_bar_style = getComputedStyle(footer_bar);
		const messages_style = getComputedStyle(messages);
		const article_style = getComputedStyle(article);
		const agent_style = getComputedStyle(agent);
		const title_style = getComputedStyle(title);
		const selected_style = getComputedStyle(selected);
		const prompt_style = getComputedStyle(prompt);
		const probe = document.createElement('span');
		probe.style.cssText = 'position:absolute;visibility:hidden;font-family:' + article_style.fontFamily + ';font-size:' + article_style.fontSize;
		probe.textContent = '0';
		document.body.appendChild(probe);
		const ch = probe.getBoundingClientRect().width;
		probe.remove();
		const agent_top = agent.getBoundingClientRect().top;
		const title_top = title.getBoundingClientRect().top;
		const selected_top = selected.getBoundingClientRect().top;
		return footer_style.backgroundColor === 'rgb(15, 15, 15)'
			&& footer_style.color === 'rgb(238, 238, 238)'
			&& footer_bar_style.backgroundColor === 'rgb(10, 10, 10)'
			&& footer_bar_style.fontSize === '16px'
			&& footer_bar_style.lineHeight === '20px'
			&& Math.abs(parseFloat(footer_bar_style.paddingLeft) - 3 * ch) < 0.5
			&& Math.abs(parseFloat(footer_bar_style.paddingRight) - 2 * ch) < 0.5
			&& agent_style.backgroundColor === 'rgb(20, 20, 20)'
			&& agent_style.fontSize === '16px'
			&& agent_style.lineHeight === '20px'
			&& Math.abs(parseFloat(agent_style.paddingLeft) - 2 * ch) < 0.5
			&& Math.abs((title.getBoundingClientRect().top - agent_top) - 20) < 1
			&& title_style.marginBottom === '20px'
			&& Math.abs((selected_top - title_top) - 40) < 1
			&& selected_style.color === 'rgb(250, 178, 131)'
			&& Number(selected_style.fontWeight) >= 700
			&& getComputedStyle(selected, '::before').content.includes('▸')
			&& getComputedStyle(summary, '::before').content.includes('▸')
			&& messages_style.padding === '0px'
			&& messages_style.fontSize === '16px'
			&& messages_style.lineHeight === '20px'
			&& article_style.borderLeftWidth === '3px'
			&& article_style.borderRadius === '0px'
			&& article_style.marginBottom === '20px'
			&& Math.abs((prompt.getBoundingClientRect().left - prompt_pane.getBoundingClientRect().left) - 0) < 1
			&& Math.abs((parseFloat(prompt_style.borderLeftWidth) + parseFloat(prompt_style.paddingLeft)) - 3 * ch) < 0.5
			&& prompt_style.color === 'rgb(238, 238, 238)'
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

	captureScreenshot(t, driver, "layout-wide.png")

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

	captureScreenshot(t, driver, "activity-sidebar.png")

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

	if err := driver.WaitEval("Array.from(document.querySelectorAll('body > header > ul li:not([hidden])')).map(li => li.innerText).join(',') === 'Chat,Agents,Assets,Facts,Findings,Samples'", 5*time.Second); err != nil {

		t.Fatal(err)

	}

	if err := driver.WaitEval("Array.from(document.querySelectorAll('body > header > ul li:not([hidden])')).map(li => li.innerText).join(',') === 'Chat,Agents,Assets,Facts,Findings,Samples'", 5*time.Second); err != nil {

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
			&& labels.join(',') === 'Chat,Agents,Bugs,Changelog,Requirements,Assets,Findings,Samples'
			&& children.join(',') === 'DIV,UL,DIV'
			&& centered
			&& hire === null
			&& dialogs.some(text => text.includes('Hire Agent')) === false;

	})()`

	if err := driver.WaitEval(header, 5*time.Second); err != nil {

		t.Fatal(err)

	}

}
