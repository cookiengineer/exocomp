package chromium

import "strings"
import "testing"

func TestParseNetscapeCookies_RoundTrip(t *testing.T) {

	content := "# Netscape HTTP Cookie File\n\n.example.com\tTRUE\t/\tTRUE\t1735689600\tsession\tabc123\n"

	cookies, err0 := ParseNetscapeCookies(content)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if len(cookies) != 1 {
		t.Fatalf("Expected one cookie, got %d", len(cookies))
	}

	if cookies[0].Domain != ".example.com" || cookies[0].Name != "session" || cookies[0].Value != "abc123" {
		t.Errorf("Unexpected cookie: %+v", cookies[0])
	}

	formatted := FormatNetscapeCookies(cookies)

	if strings.Contains(formatted, ".example.com\tTRUE\t/\tTRUE\t1735689600\tsession\tabc123") == false {
		t.Errorf("Expected a round-tripped cookie line, got %q", formatted)
	}

}

func TestParseNetscapeCookies_RejectsEmpty(t *testing.T) {

	_, err0 := ParseNetscapeCookies("# only a header\n")

	if err0 == nil {
		t.Errorf("Expected an empty cookie file to fail")
	}

}
