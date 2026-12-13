package yaml_test

import "exocomp/parsers/yaml"
import "testing"

func TestMarshalSortsObjectKeys(t *testing.T) {

	value := struct {
		Name  string `yaml:"name"`
		Model string `yaml:"model"`
		Debug bool   `yaml:"debug"`
	}{
		Name:  "test",
		Model: "model",
		Debug: true,
	}

	out, err := yaml.Marshal(value)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	expected := "debug: true\nmodel: model\nname: test\n"

	if string(out) != expected {
		t.Fatalf("expected sorted output %q, got: %q", expected, string(out))
	}

}

func TestMarshalStructArray(t *testing.T) {

	type capability struct {
		Type  string `yaml:"type"`
		Scope string `yaml:"scope"`
	}

	type document struct {
		Capabilities []capability `yaml:"required-capabilities"`
	}

	value := document{
		Capabilities: []capability{
			{Type: "network.Connect", Scope: "example.com"},
		},
	}

	out, err := yaml.Marshal(value)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	expected := "required-capabilities:\n  - scope: example.com\n    type: network.Connect\n"

	if string(out) != expected {
		t.Fatalf("expected struct array output %q, got: %q", expected, string(out))
	}

	decoded := document{}
	err2 := yaml.Unmarshal(out, &decoded)

	if err2 != nil {
		t.Fatalf("expected no error, got: %v", err2)
	}

	if len(decoded.Capabilities) != 1 {
		t.Fatalf("expected one capability, got %d", len(decoded.Capabilities))
	}

	if decoded.Capabilities[0].Type != "network.Connect" || decoded.Capabilities[0].Scope != "example.com" {
		t.Errorf("expected capability to roundtrip")
	}

}
