package assets

import utils_chat "exocomp/utils/chat"
import utils_findings "exocomp/utils/findings"
import "strings"
import "testing"

func TestAssets_ImportFfuf(t *testing.T) {

	tool, sandbox := newTestAssets(t)

	path := writeAssetFixture(t, sandbox, "ffuf", `{"config":{"headers":{"Authorization":"Bearer TOP-SECRET"}},"results":[{"input":{"FUZZ":"admin"},"status":200,"length":123,"words":4,"lines":5,"content-type":"text/html","redirectlocation":"","duration":1500000,"url":"https://example.com/admin","host":"example.com"}]}`)

	result, err0 := tool.Import(utils_chat.Arguments{"path": path, "format": "ffuf", "in_scope": true})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	if strings.Contains(result, "Created 1 assets") == false {
		t.Errorf("Expected one created asset, got %q", result)
	}

	entries, err1 := utils_findings.ReadAssetsIndex(tool.Playground)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if len(entries) != 1 {
		t.Fatalf("Expected one asset, got %d", len(entries))
	}

	asset := entries[0]

	if asset.Type != "endpoint" {
		t.Errorf("Expected endpoint asset, got %q", asset.Type)
	}

	if asset.Props["status_code"] != "200" {
		t.Errorf("Expected status code, got %q", asset.Props["status_code"])
	}

	if asset.Props["content_length"] != "123" {
		t.Errorf("Expected content length, got %q", asset.Props["content_length"])
	}

	if asset.Props["input.FUZZ"] != "admin" {
		t.Errorf("Expected input property, got %q", asset.Props["input.FUZZ"])
	}

	for _, value := range asset.Props {

		if strings.Contains(value, "TOP-SECRET") == true {
			t.Errorf("Expected ffuf config headers not to be imported, got %q", value)
		}

	}

}

func TestAssets_ImportFingerprintx(t *testing.T) {

	tool, sandbox := newTestAssets(t)

	path := writeAssetFixture(t, sandbox, "fingerprintx", `{"ip":"127.0.0.1","port":8000,"service":"http","transport":"tcp","metadata":{"status":"200 OK","statusCode":200,"version":"SimpleHTTP/0.6","responseHeaders":{"Server":["SimpleHTTP/0.6"]}}}`)

	result, err0 := tool.Import(utils_chat.Arguments{"path": path, "format": "fingerprintx", "in_scope": true})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	entries, err1 := utils_findings.ReadAssetsIndex(tool.Playground)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	types := map[string]int{}

	for _, entry := range entries {
		types[string(entry.Type)]++
	}

	if types["port"] != 1 || types["service"] != 1 || types["url"] != 1 || types["technology"] != 1 {
		t.Errorf("Expected port, service, url and technology assets, got %v", types)
	}

}
