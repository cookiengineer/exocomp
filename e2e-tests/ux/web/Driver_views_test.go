package webux

import "e2e/harness"
import "net/http"
import "os"
import "os/exec"
import "path/filepath"
import "testing"
import "time"

func startSessionFixtureServer(t *testing.T, fixture_name string, role string) *serverProcess {

	t.Helper()

	return startSessionFixtureServerWithSession(t, fixture_name, role, true)

}

func startSessionFixtureServerWithoutSession(t *testing.T, fixture_name string, role string) *serverProcess {

	t.Helper()

	return startSessionFixtureServerWithSession(t, fixture_name, role, false)

}

func startSessionFixtureServerWithSession(t *testing.T, fixture_name string, role string, keep_session bool) *serverProcess {

	t.Helper()

	fixture_dir := filepath.Join(harness.RepositoryRoot(), "sessions", fixture_name)
	workspace := harness.PrepareSessionFixture(t, fixture_dir)

	if keep_session == false {

		err := os.Remove(filepath.Join(workspace, ".exocomp", "session.json"))

		if err != nil && os.IsNotExist(err) == false {
			t.Fatal(err)
		}

	}

	home := t.TempDir()
	scenario := newScenario()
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

func openView(t *testing.T, driver *Driver, name string) {

	t.Helper()

	expression := `(() => { const link = document.querySelector('body > header a[data-view="` + name + `"]'); if (link === null) { return false; } link.click(); return document.querySelector('section[data-name="` + name + `"]').dataset.state === 'active'; })()`

	if err := driver.WaitEval(expression, 5*time.Second); err != nil {
		t.Fatal(err)
	}

}

func navigateFixturePage(t *testing.T, driver *Driver, url string, expression string) {

	t.Helper()

	if err := driver.Page.Navigate(url); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval(expression, 10*time.Second); err != nil {
		t.Fatal(err)
	}

}

func TestSessionFixtureStandaloneViewPages(t *testing.T) {

	process := startSessionFixtureServer(t, "development", "software-lead")
	driver := openPage(t, process)

	pages := []struct {
		path       string
		view       string
		expression string
	}{
		{"agents.html", "agents", "Array.from(document.querySelectorAll('header ul li:not([hidden])')).map(li => li.innerText).join(',') === 'Chat,Agents,Bugs,Changelog,Requirements,Assets,Findings,Samples' && document.querySelectorAll('agent-timeline .agent-lane').length === 3 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'agents'"},
		{"bugs.html", "bugs", "document.querySelectorAll('bug-table tr[data-key]').length === 5 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'bugs'"},
		{"changelog.html", "changelog", "document.querySelectorAll('changelog-table tr[data-key]').length === 9 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'changelog'"},
		{"requirements.html", "requirements", "document.querySelector('requirement-table').innerText.includes('Fibonacci') && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'requirements'"},
		{"samples.html", "samples", "document.querySelectorAll('sample-table tr[data-key]').length === 3 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'samples'"},
	}

	for _, page := range pages {
		navigateFixturePage(t, driver, process.url+page.path, `document.querySelector('section[data-name="`+page.view+`"]').dataset.state === 'active' && (`+page.expression+`)`)
	}

	process2 := startSessionFixtureServer(t, "pentest", "pentest-lead")
	driver2 := openPage(t, process2)

	pages2 := []struct {
		path       string
		view       string
		expression string
	}{
		{"agents.html", "agents", "Array.from(document.querySelectorAll('header ul li:not([hidden])')).map(li => li.innerText).join(',') === 'Chat,Agents,Assets,Facts,Findings,Samples' && document.querySelectorAll('agent-timeline .agent-lane').length === 4"},
		{"assets.html", "assets", "document.querySelectorAll('asset-table tr[data-key]').length === 13 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'assets'"},
		{"facts.html", "facts", "document.querySelectorAll('fact-table tr[data-key]').length === 7 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'facts'"},
		{"findings.html", "findings", "document.querySelectorAll('finding-table tr[data-key]').length === 5 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'findings'"},
	}

	for _, page := range pages2 {
		navigateFixturePage(t, driver2, process2.url+page.path, `document.querySelector('section[data-name="`+page.view+`"]').dataset.state === 'active' && (`+page.expression+`)`)
	}

}

func TestSessionFixtureDevelopmentViews(t *testing.T) {

	process := startSessionFixtureServer(t, "development", "software-lead")
	driver := openPage(t, process)

	openView(t, driver, "agents")

	if err := driver.WaitEval("document.querySelectorAll('agent-timeline .agent-lane').length === 3", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelectorAll('agent-timeline .timeline-spawn-link').length === 2 && document.querySelectorAll('agent-timeline .timeline-tool-call[data-kind=\"error\"]').length >= 2 && document.querySelectorAll('agent-timeline .timeline-message[data-role=\"tool\"]').length > 0 && document.querySelectorAll('agent-timeline .timeline-sequence-marker').length >= 3 && document.querySelectorAll('agent-timeline .timeline-gap').length >= 1 && document.querySelectorAll('agent-timeline .timeline-count').length >= 1", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("document.querySelector('agent-timeline .timeline-hit[data-hit=\"message\"]').getBoundingClientRect().width >= 16 && document.querySelector('agent-timeline .timeline-hit[data-hit=\"tool\"]').getBoundingClientRect().width >= 16", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const call = document.querySelector('agent-timeline .timeline-hit[data-kind=\"spawn\"]'); call.dispatchEvent(new MouseEvent('click', {bubbles:true})); const dialog = document.querySelector('dialog[data-name=\"agent-detail\"]'); return dialog.open && dialog.innerText.includes('Tool Call') && dialog.innerText.includes('agents.Hire'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { document.querySelector('dialog[data-name=\"agent-detail\"] button[data-action=\"close\"]').click(); const group = document.querySelector('agent-timeline .timeline-hit[data-key*=\"|messages|\"]'); group.dispatchEvent(new MouseEvent('click', {bubbles:true})); const dialog = document.querySelector('dialog[data-name=\"agent-detail\"]'); return dialog.open && dialog.innerText.includes('Message 1') && dialog.innerText.includes('Message 2'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { document.querySelector('dialog[data-name=\"agent-detail\"] button[data-action=\"close\"]').click(); return true; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const before = Number(document.querySelector('agent-timeline svg').getAttribute('width')); const select = document.querySelector('agents-sidebar select[data-filter=\"zoom\"]'); select.value = '2'; select.dispatchEvent(new Event('change', {bubbles:true})); const after = Number(document.querySelector('agent-timeline svg').getAttribute('width')); return after > before; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('agents-sidebar select[data-filter=\"zoom\"]'); select.value = 'fit'; select.dispatchEvent(new Event('change', {bubbles:true})); return true; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const scroll = document.querySelector('agent-timeline .timeline-scroll'); if (scroll === null || scroll.scrollWidth <= scroll.clientWidth) { return false; } scroll.scrollLeft = 240; return Math.abs(scroll.scrollLeft - 240) < 2; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	time.Sleep(2600 * time.Millisecond)

	if err := driver.WaitEval("(() => { const scroll = document.querySelector('agent-timeline .timeline-scroll'); return scroll !== null && Math.abs(scroll.scrollLeft - 240) < 2; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-development-agents.png")

	openView(t, driver, "bugs")

	if err := driver.WaitEval("document.querySelectorAll('bug-table tbody[data-package]').length === 3 && document.querySelectorAll('bug-table tr[data-key]').length === 5 && document.querySelector('bug-table').innerText.includes('CLI accepts negative indexes without validation.')", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const rows = Array.from(document.querySelectorAll('bug-table tr[data-key]')); const row = rows.find(item => item.innerText.includes('CLI accepts negative indexes')); row.click(); const dialog = document.querySelector('dialog[data-name=\"bug-detail\"]'); return dialog.open && dialog.innerText.includes('cmd/fibonacci') && dialog.innerText.includes('CLI accepts negative indexes without validation.'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { document.querySelector('dialog[data-name=\"bug-detail\"] button[data-action=\"close\"]').click(); return true; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('bugs-sidebar select[data-filter=\"status\"]'); select.value = 'fixed'; select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('bug-table'); return table.innerText.includes('Off-by-one error for zero-based input.') && table.innerText.includes('CLI accepts negative indexes') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('bugs-sidebar select[data-filter=\"status\"]'); select.value = 'all'; select.dispatchEvent(new Event('change', {bubbles:true})); const input = document.querySelector('bugs-sidebar input[data-filter=\"query\"]'); input.value = 'JSONHandler'; input.dispatchEvent(new Event('input', {bubbles:true})); const table = document.querySelector('bug-table'); return table.innerText.includes('JSONHandler.Serve') && table.innerText.includes('Fibonacci') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-development-bugs.png")

	openView(t, driver, "changelog")

	if err := driver.WaitEval("document.querySelectorAll('changelog-table tbody[data-package]').length === 3 && document.querySelectorAll('changelog-table tr[data-key]').length === 9 && document.querySelector('changelog-table').innerText.includes('Exposed memoized sequence helper.')", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('changelog-sidebar select[data-filter=\"type\"]'); select.value = 'Remove'; select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('changelog-table'); return table.innerText.includes('Removed unused Payload helper.') && table.innerText.includes('Exposed memoized sequence helper.') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-development-changelog.png")

	openView(t, driver, "requirements")

	if err := driver.WaitEval("document.querySelector('requirement-table').innerText.includes('Fibonacci') && document.querySelector('requirement-table').innerText.includes('Mean') && document.querySelector('requirement-table').innerText.includes('implemented')", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const rows = Array.from(document.querySelectorAll('requirement-table tr[data-key]')); const row = rows.find(item => item.innerText.includes('Mean')); row.click(); const dialog = document.querySelector('dialog[data-name=\"requirement-detail\"]'); return dialog.open && dialog.innerText.includes('func Mean(values []float64) float64') && dialog.innerText.includes('Returns the arithmetic mean; planned for statistics helpers.'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { document.querySelector('dialog[data-name=\"requirement-detail\"] button[data-action=\"close\"]').click(); return true; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('requirements-sidebar select[data-filter=\"state\"]'); select.value = 'unimplemented'; select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('requirement-table'); return table.innerText.includes('Mean') && table.innerText.includes('Cache') && table.innerText.includes('Fibonacci') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-development-requirements.png")

}

func TestSessionFixtureDevelopmentSamplesView(t *testing.T) {

	process := startSessionFixtureServerWithoutSession(t, "development", "reverser")
	driver := openPage(t, process)

	openView(t, driver, "samples")

	if err := driver.WaitEval("document.querySelectorAll('sample-table tr[data-key]').length === 3 && document.querySelector('sample-table').innerText.includes('dropper.bin') && document.querySelector('sample-table').innerText.includes('DemoLoader') && document.querySelector('sample-table').innerText.includes('PhishKit') && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'samples'", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const rows = Array.from(document.querySelectorAll('sample-table tr[data-key]')); const row = rows.find(item => item.innerText.includes('dropper.bin')); row.click(); const dialog = document.querySelector('dialog[data-name=\"sample-detail\"]'); return dialog.open && dialog.innerText.includes('smp_a1b2c3d4') && dialog.innerText.includes('DemoLoader') && dialog.innerText.includes('64 B'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { document.querySelector('dialog[data-name=\"sample-detail\"] button[data-action=\"close\"]').click(); return true; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('samples-sidebar select[data-filter=\"format\"]'); select.value = 'pe'; select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('sample-table'); return document.querySelectorAll('sample-table tr[data-key]').length === 1 && table.innerText.includes('installer.exe') && table.innerText.includes('dropper.bin') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('samples-sidebar select[data-filter=\"format\"]'); select.value = 'all'; select.dispatchEvent(new Event('change', {bubbles:true})); const input = document.querySelector('samples-sidebar input[data-filter=\"query\"]'); input.value = 'PhishKit'; input.dispatchEvent(new Event('input', {bubbles:true})); const table = document.querySelector('sample-table'); return document.querySelectorAll('sample-table tr[data-key]').length === 1 && table.innerText.includes('invoice.pdf') && table.innerText.includes('installer.exe') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-development-samples.png")

}

func TestSessionFixtureSamplesViewForCoordinatorRoles(t *testing.T) {

	for _, role := range []string{"software-lead", "pentest-lead"} {

		t.Run(role, func(t *testing.T) {

			process := startSessionFixtureServerWithoutSession(t, "development", role)
			driver := openPage(t, process)

			openView(t, driver, "samples")

			expression := "Array.from(document.querySelectorAll('header ul li:not([hidden])')).some(li => li.innerText === 'Samples') && document.querySelectorAll('sample-table tr[data-key]').length === 3 && document.querySelector('header ul li[data-state=\"active\"] a').dataset.view === 'samples'"

			if err := driver.WaitEval(expression, 10*time.Second); err != nil {
				t.Fatal(err)
			}

		})

	}

}

func TestSessionFixtureRoleNavigation(t *testing.T) {

	cases := []struct {
		role   string
		labels string
	}{
		{"coder", "Chat,Agents,Bugs,Changelog,Requirements"},
		{"reverser", "Chat,Agents,Changelog,Assets,Facts,Samples"},
		{"summarizer", "Chat,Agents"},
	}

	for _, testcase := range cases {

		t.Run(testcase.role, func(t *testing.T) {

			process := startSessionFixtureServerWithoutSession(t, "development", testcase.role)
			driver := openPage(t, process)

			expression := "Array.from(document.querySelectorAll('header ul li:not([hidden])')).map(li => li.innerText).join(',') === '" + testcase.labels + "'"

			if err := driver.WaitEval(expression, 10*time.Second); err != nil {
				t.Fatal(err)
			}

		})

	}

}

func TestSessionFixturePentestViews(t *testing.T) {

	process := startSessionFixtureServer(t, "pentest", "pentest-lead")
	driver := openPage(t, process)

	openView(t, driver, "agents")

	if err := driver.WaitEval("document.querySelectorAll('agent-timeline .agent-lane').length === 4 && document.querySelectorAll('agent-timeline .agent-lane[data-status=\"failed\"]').length === 1 && document.querySelectorAll('agent-timeline .timeline-spawn-link').length === 2", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-pentest-agents.png")

	openView(t, driver, "assets")

	if err := driver.WaitEval("document.querySelectorAll('asset-table tr[data-key]').length === 13 && document.querySelector('asset-table').innerText.includes('https://api.example.test/v1/users') && document.querySelector('asset-table').innerText.includes('203.0.113.10')", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const rows = Array.from(document.querySelectorAll('asset-table tr[data-key]')); const row = rows.find(item => item.innerText.includes('https://api.example.test/v1/users')); row.click(); const dialog = document.querySelector('dialog[data-name=\"asset-detail\"]'); return dialog.open && dialog.innerText.includes('method=GET') && dialog.innerText.includes('katana'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { document.querySelector('dialog[data-name=\"asset-detail\"] button[data-action=\"close\"]').click(); return true; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('assets-sidebar select[data-filter=\"type\"]'); select.value = 'certificate'; select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('asset-table'); return table.innerText.includes('CN=api.example.test') && table.innerText.includes('https://api.example.test/v1/users') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const type_select = document.querySelector('assets-sidebar select[data-filter=\"type\"]'); type_select.value = 'all'; type_select.dispatchEvent(new Event('change', {bubbles:true})); const scope_select = document.querySelector('assets-sidebar select[data-filter=\"scope\"]'); scope_select.value = 'out'; scope_select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('asset-table'); return table.innerText.includes('s3://example-backups') && table.innerText.includes('POST /v1/login') && table.innerText.includes('example.test:443') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-pentest-assets.png")

	openView(t, driver, "facts")

	if err := driver.WaitEval("document.querySelectorAll('fact-table tr[data-key]').length === 7 && document.querySelector('fact-table').innerText.includes('Health endpoint returns HTTP 200') && document.querySelector('fact-table').innerText.includes('TCP 445 is filtered from the attack host')", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const rows = Array.from(document.querySelectorAll('fact-table tr[data-key]')); const row = rows.find(item => item.innerText.includes('Health endpoint returns HTTP 200')); row.click(); const dialog = document.querySelector('dialog[data-name=\"fact-detail\"]'); return dialog.open && dialog.innerText.includes('The /health endpoint returns 200 OK with a JSON status body.') && dialog.innerText.includes('GET https://api.example.test/health => 200 OK'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { document.querySelector('dialog[data-name=\"fact-detail\"] button[data-action=\"close\"]').click(); return true; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('facts-sidebar select[data-filter=\"kind\"]'); select.value = 'negative'; select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('fact-table'); return table.innerText.includes('TCP 445 is filtered from the attack host') && table.innerText.includes('Health endpoint returns HTTP 200') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const kind_select = document.querySelector('facts-sidebar select[data-filter=\"kind\"]'); kind_select.value = 'all'; kind_select.dispatchEvent(new Event('change', {bubbles:true})); const confirmed_select = document.querySelector('facts-sidebar select[data-filter=\"confirmed\"]'); confirmed_select.value = 'confirmed'; confirmed_select.dispatchEvent(new Event('change', {bubbles:true})); return document.querySelectorAll('fact-table tr[data-key]').length === 3; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-pentest-facts.png")

	openView(t, driver, "findings")

	if err := driver.WaitEval("document.querySelectorAll('finding-table tr[data-key]').length === 5 && document.querySelector('finding-table').innerText.includes('SQL injection in user lookup') && document.querySelector('finding-table').innerText.includes('critical') && document.querySelector('finding-table').innerText.includes('false_positive')", 10*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const select = document.querySelector('findings-sidebar select[data-filter=\"severity\"]'); select.value = 'critical'; select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('finding-table'); return document.querySelectorAll('finding-table tr[data-key]').length === 1 && table.innerText.includes('SQL injection in user lookup'); })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	if err := driver.WaitEval("(() => { const severity_select = document.querySelector('findings-sidebar select[data-filter=\"severity\"]'); severity_select.value = 'all'; severity_select.dispatchEvent(new Event('change', {bubbles:true})); const status_select = document.querySelector('findings-sidebar select[data-filter=\"status\"]'); status_select.value = 'fixed'; status_select.dispatchEvent(new Event('change', {bubbles:true})); const table = document.querySelector('finding-table'); return table.innerText.includes('SSRF in webhook preview') && table.innerText.includes('SQL injection in user lookup') === false; })()", 5*time.Second); err != nil {
		t.Fatal(err)
	}

	captureScreenshot(t, driver, "session-pentest-findings.png")

}
