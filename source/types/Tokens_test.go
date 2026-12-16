package types

import "testing"

func TestTokens_ParseTokens(t *testing.T) {

	tests := map[string]Tokens{
		"15000": 15000,
		"20k":   20000,
		"1M":    1000000,
		"1.5k":  1500,
		"0":     0,
	}

	for raw, expected := range tests {

		tokens := Tokens(0)
		err0 := tokens.ParseTokens(raw)

		if err0 != nil {
			t.Errorf("Expected %q to parse, got %v", raw, err0)
		} else if tokens != expected {
			t.Errorf("Expected %q to be %d, got %d", raw, expected, tokens)
		}

	}

}

func TestTokens_ParseTokensRejectsInvalidValues(t *testing.T) {

	for _, raw := range []string{"", "k", "1.5", "12x", "abc", "999999999999999999999999"} {

		tokens := Tokens(0)

		if err := tokens.ParseTokens(raw); err == nil {
			t.Errorf("Expected %q to fail", raw)
		}

	}

}

func TestParseConfig_YAMLTokensSuffix(t *testing.T) {

	data := []byte(`
name: Test
role: software-lead
model: test-model
compaction:
  keep: 20k
`)

	config, err0 := ParseConfig(data)

	if err0 != nil {
		t.Fatalf("Expected valid config, got %v", err0)
	}

	if config.Compaction.Keep != 20000 {
		t.Errorf("Expected keep tokens 20000, got %d", config.Compaction.Keep)
	}

}

func TestParseConfig_JSONTokensSuffix(t *testing.T) {

	data := []byte(`{"name":"Test","role":"software-lead","model":"test-model","compaction":{"keep":"1M"}}`)

	config, err0 := ParseConfig(data)

	if err0 != nil {
		t.Fatalf("Expected valid config, got %v", err0)
	}

	if config.Compaction.Keep != 1000000 {
		t.Errorf("Expected keep tokens 1000000, got %d", config.Compaction.Keep)
	}

}

func TestParseProvider_YAMLContextLengthSuffix(t *testing.T) {

	data := []byte(`
model: cloud-model
url: https://example.test
context_length: 128k
`)

	provider, err0 := ParseProvider(data)

	if err0 != nil {
		t.Fatalf("Expected valid provider, got %v", err0)
	}

	if provider.ContextLength != 128000 {
		t.Errorf("Expected context length 128000, got %d", provider.ContextLength)
	}

}

func TestParseProvider_JSONContextLengthSuffix(t *testing.T) {

	data := []byte(`{"model":"cloud-model","url":"https://example.test","context_length":"1M"}`)

	provider, err0 := ParseProvider(data)

	if err0 != nil {
		t.Fatalf("Expected valid provider, got %v", err0)
	}

	if provider.ContextLength != 1000000 {
		t.Errorf("Expected context length 1000000, got %d", provider.ContextLength)
	}

}
