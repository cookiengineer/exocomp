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

func newInterceptBrowser(t *testing.T) (*Browser, string, string) {

	t.Helper()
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
	tool := NewBrowser([]string{
		"Open", "Close", "Navigate", "Content", "Eval",
		"Intercept", "InterceptList", "InterceptDisable",
	}, sandbox, sandbox, "Peanut Webscanner", capabilities)

	result, err2 := tool.Open(utils_chat.Arguments{})

	if err2 != nil {
		t.Skipf("Chromium could not start in this sandbox: %v", err2)
	}

	id := result[strings.Index(result, "\"")+1 : strings.LastIndex(result, "\"")]

	return tool, id, sandbox

}

func TestBrowser_InterceptRequestHeader(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(writer, "<html><body>header=%s</body></html>", request.Header.Get("X-Exocomp"))
	}))

	defer server.Close()

	tool, id, _ := newInterceptBrowser(t)
	defer tool.Close(id)

	_, err0 := tool.Intercept(utils_chat.Arguments{
		"session_id":  id,
		"url_pattern": "*",
		"stage":       "request",
		"set_headers": map[string]any{"X-Exocomp": "yes"},
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if _, err1 := tool.Navigate(utils_chat.Arguments{"session_id": id, "url": server.URL}); err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	content, err2 := tool.Content(utils_chat.Arguments{"session_id": id})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(content, "header=yes") == false {
		t.Errorf("Expected intercepted request header, got %q", content)
	}

	list, err3 := tool.InterceptList(utils_chat.Arguments{"session_id": id})

	if err3 != nil {
		t.Fatalf("Expected %v to be nil", err3)
	}

	if strings.Contains(list, "X-Exocomp: yes") == false {
		t.Errorf("Expected intercepted header in list, got %q", list)
	}

	if _, err4 := tool.InterceptDisable(utils_chat.Arguments{"session_id": id}); err4 != nil {
		t.Fatalf("Expected %v to be nil", err4)
	}

	if _, err5 := tool.Navigate(utils_chat.Arguments{"session_id": id, "url": server.URL}); err5 != nil {
		t.Fatalf("Expected %v to be nil", err5)
	}

	content, err6 := tool.Content(utils_chat.Arguments{"session_id": id})

	if err6 != nil {
		t.Fatalf("Expected %v to be nil", err6)
	}

	if strings.Contains(content, "header=yes") == true {
		t.Errorf("Expected interception to be disabled, got %q", content)
	}

}

func TestBrowser_InterceptResponseBody(t *testing.T) {

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/html")
		fmt.Fprint(writer, "<html><body>original</body></html>")
	}))

	defer server.Close()

	tool, id, _ := newInterceptBrowser(t)
	defer tool.Close(id)

	_, err0 := tool.Intercept(utils_chat.Arguments{
		"session_id":    id,
		"url_pattern":   "*",
		"stage":         "response",
		"response_body": "<html><body>rewritten</body></html>",
	})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if _, err1 := tool.Navigate(utils_chat.Arguments{"session_id": id, "url": server.URL}); err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	content, err2 := tool.Content(utils_chat.Arguments{"session_id": id})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(content, "rewritten") == false {
		t.Errorf("Expected rewritten response body, got %q", content)
	}

}
