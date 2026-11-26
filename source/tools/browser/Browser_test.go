package browser

import "exocomp/tools/testutil"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_chromium "exocomp/utils/chromium"
import "context"
import "os"
import "path/filepath"
import "strings"
import "time"
import "testing"

func TestBrowser_SchemaMatchesMethods(t *testing.T) {

	tool := NewBrowser([]string{
		"Open", "Close", "List", "Navigate", "Content", "Eval",
		"Click", "Type", "Wait", "Network", "Request", "Screenshot",
		"CookiesList", "CookiesImport", "CookiesExport",
	}, t.TempDir(), t.TempDir(), "Peanut Webscanner", utils_capabilities.NewSet())

	schemas := tool.Schemas()

	if len(schemas) != len(tool.Methods) {
		t.Errorf("Expected %d schemas, got %d", len(tool.Methods), len(schemas))
	}

}

func TestBrowser_OpenIntegration(t *testing.T) {

	testutil.RequireSandbox(t)

	if _, err0 := utils_chromium.FindChromium(); err0 != nil {
		t.Skip("Chromium is not installed")
	}

	capabilities := utils_capabilities.NewSet()
	err1 := capabilities.Grant([]types.Capability{
		{Type: types.CapabilityNetworkConnect, Scope: "127.0.0.1"},
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	sandbox := t.TempDir()
	tool := NewBrowser([]string{"Open", "Close", "Content", "Eval", "List"}, sandbox, sandbox, "Peanut Webscanner", capabilities)

	result, err2 := tool.Open(utils_chat.Arguments{
		"url": "data:text/html,<title>Exocomp</title><body>hello browser</body>",
	})

	if err2 != nil {
		logs, _ := filepath.Glob(filepath.Join(sandbox, ".browser", "*", "chromium.log"))

		for _, log := range logs {
			data, _ := os.ReadFile(log)
			t.Logf("chromium log %s:\n%s", log, string(data))
		}

		t.Skipf("Chromium could not start in this sandbox: %v", err2)
	}

	id := result[strings.Index(result, "\"")+1 : strings.LastIndex(result, "\"")]

	content, err3 := tool.Content(utils_chat.Arguments{"session_id": id})

	if err3 != nil {
		t.Fatalf("Expected %v to be nil", err3)
	}

	if strings.Contains(content, "hello browser") == false {
		t.Errorf("Expected page content, got %q", content)
	}

	title, err4 := tool.Eval(utils_chat.Arguments{"session_id": id, "expression": "document.title"})

	if err4 != nil {
		t.Fatalf("Expected %v to be nil", err4)
	}

	if strings.Contains(title, "Exocomp") == false {
		t.Errorf("Expected page title, got %q", title)
	}

	session := tool.sessions[id]

	if session == nil {
		t.Fatalf("Expected the browser session to exist")
	}

	cookie_ctx, cookie_cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cookie_cancel()

	err5 := session.Browser.SetCookies(cookie_ctx, []utils_chromium.Cookie{
		{Name: "exocomp", Value: "test", Domain: "example.com", Path: "/"},
	})

	if err5 != nil {
		t.Fatalf("Expected %v to be nil", err5)
	}

	cookies, err6 := session.Browser.GetCookies(cookie_ctx)

	if err6 != nil {
		t.Fatalf("Expected %v to be nil", err6)
	}

	found := false

	for _, cookie := range cookies {

		if cookie.Name == "exocomp" && cookie.Value == "test" {
			found = true
		}

	}

	if found == false {
		t.Errorf("Expected the set cookie to be present")
	}

	_, err7 := tool.Close(id)

	if err7 != nil {
		t.Fatalf("Expected %v to be nil", err7)
	}

}
