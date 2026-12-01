package browser

import "exocomp/tools/testutil"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_chromium "exocomp/utils/chromium"
import "fmt"
import "net/http"
import "net/http/httptest"
import "strings"
import "testing"

func TestBrowser_InterceptResponseStatusAndHeader(t *testing.T) {

	testutil.RequireSandbox(t)

	if _, err0 := utils_chromium.FindChromium(); err0 != nil {
		t.Skip("Chromium is not installed")
	}

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {

		if request.URL.Path == "/status" {
			writer.WriteHeader(http.StatusTeapot)
			fmt.Fprint(writer, "teapot")
			return
		}

		writer.Header().Set("Content-Type", "text/html")
		fmt.Fprint(writer, "<html><body>page</body></html>")

	}))

	defer server.Close()

	capabilities := utils_capabilities.NewSet()
	err1 := capabilities.Grant([]types.Capability{
		{Type: types.CapabilityNetworkConnect, Scope: "127.0.0.1"},
	})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	sandbox := t.TempDir()
	tool := NewBrowser([]string{
		"Open", "Close", "Navigate", "Content", "Eval",
		"Intercept", "InterceptList", "InterceptDisable",
	}, sandbox, sandbox, "Peanut Webscanner", capabilities)

	result, err2 := tool.Open(utils_chat.Arguments{})

	if err2 != nil {
		t.Skipf("Chromium could not start in this sandbox: %v", err2)
	}

	id := result[strings.Index(result, "\"")+1 : strings.LastIndex(result, "\"")]
	defer tool.Close(id)

	if _, err3 := tool.Navigate(utils_chat.Arguments{"session_id": id, "url": server.URL + "/page"}); err3 != nil {
		t.Fatalf("Expected %v to be nil", err3)
	}

	_, err4 := tool.Intercept(utils_chat.Arguments{
		"session_id":  id,
		"url_pattern": "*/status",
		"stage":       "response",
		"status":      200,
		"set_headers": map[string]any{"X-Intercepted": "yes"},
	})

	if err4 != nil {
		t.Fatalf("Expected %v to be nil", err4)
	}

	expression := fmt.Sprintf(`fetch(%q).then(r => r.status + ":" + r.headers.get("X-Intercepted"))`, server.URL+"/status")

	value, err5 := tool.Eval(utils_chat.Arguments{"session_id": id, "expression": expression})

	if err5 != nil {
		t.Fatalf("Expected %v to be nil", err5)
	}

	if strings.Contains(value, "200:yes") == false {
		t.Errorf("Expected rewritten status and header, got %q", value)
	}

}
