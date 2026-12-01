package findings

import "strings"
import "testing"

func TestRedactSecrets(t *testing.T) {

	header := RedactSecrets("Authorization: Bearer supersecret")
	query := RedactSecrets("https://example.com/?token=supersecret&next=1")
	userinfo := RedactSecrets("https://user:password@example.com/")
	bearer := RedactSecrets("Bearer eyJhbGciOiJIUzI1NiJ9.payload.signature")
	aws := RedactSecrets("AKIAIOSFODNN7EXAMPLE")
	github := RedactSecrets("ghp_abcdefghijklmnopqrstuvwxyz0123456789")
	jwt := RedactSecrets("eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.signature")

	if strings.Contains(header, "supersecret") == true {
		t.Errorf("Expected authorization header to be redacted, got %q", header)
	}

	if strings.Contains(query, "supersecret") == true {
		t.Errorf("Expected query token to be redacted, got %q", query)
	}

	if strings.Contains(userinfo, "password") == true {
		t.Errorf("Expected URL userinfo to be redacted, got %q", userinfo)
	}

	if strings.Contains(bearer, "eyJhbGciOiJIUzI1NiJ9") == true {
		t.Errorf("Expected bearer token to be redacted, got %q", bearer)
	}

	if strings.Contains(aws, "AKIAIOSFODNN7EXAMPLE") == true {
		t.Errorf("Expected AWS key to be redacted, got %q", aws)
	}

	if strings.Contains(github, "ghp_abcdefghijklmnopqrstuvwxyz0123456789") == true {
		t.Errorf("Expected GitHub token to be redacted, got %q", github)
	}

	if strings.Contains(jwt, "eyJhbGciOiJIUzI1NiJ9") == true {
		t.Errorf("Expected JWT to be redacted, got %q", jwt)
	}

}
