package cli

import "testing"

func TestParseConfig_PromptKeepsEquals(t *testing.T) {

	directory := t.TempDir()

	config := ParseConfig([]string{
		"--playground=" + directory,
		"--sandbox=" + directory,
		"--prompt=Use a request like https://example.com/?id=1 and keep it intact.",
	})

	if config == nil {
		t.Fatalf("Expected a config to be parsed")
	}

	expected := "Use a request like https://example.com/?id=1 and keep it intact."

	if config.Prompt != expected {
		t.Errorf("Expected prompt %q, got %q", expected, config.Prompt)
	}

}

func TestParseConfig_PromptKeepsMultiline(t *testing.T) {

	directory := t.TempDir()

	config := ParseConfig([]string{
		"--playground=" + directory,
		"--sandbox=" + directory,
		"--prompt=First line\nSecond line with id=2",
	})

	if config == nil {
		t.Fatalf("Expected a config to be parsed")
	}

	expected := "First line\nSecond line with id=2"

	if config.Prompt != expected {
		t.Errorf("Expected prompt %q, got %q", expected, config.Prompt)
	}

}

func TestParseConfig_PromptKeepsQuotedMultiline(t *testing.T) {

	directory := t.TempDir()

	config := ParseConfig([]string{
		"--playground=" + directory,
		"--sandbox=" + directory,
		"--prompt=\"First line\nSecond line with id=3\"",
	})

	if config == nil {
		t.Fatalf("Expected a config to be parsed")
	}

	expected := "First line\nSecond line with id=3"

	if config.Prompt != expected {
		t.Errorf("Expected prompt %q, got %q", expected, config.Prompt)
	}

}

func TestParseConfig_CustomRole(t *testing.T) {

	directory := t.TempDir()

	config := ParseConfig([]string{
		"--playground=" + directory,
		"--sandbox=" + directory,
		"--role=recon-worker",
	})

	if config == nil {
		t.Fatalf("Expected a config to be parsed")
	}

	if config.Role != "recon-worker" {
		t.Errorf("Expected role %q, got %q", "recon-worker", config.Role)
	}

}

func TestParseConfig_Harness(t *testing.T) {

	directory := t.TempDir()

	config := ParseConfig([]string{
		"--playground=" + directory,
		"--sandbox=" + directory,
		"--harness=coder",
	})

	if config == nil {
		t.Fatalf("Expected a config to be parsed")
	}

	if config.Harness != "coder" {
		t.Errorf("Expected harness %q, got %q", "coder", config.Harness)
	}

}

func TestParseConfig_ModelKeepsEquals(t *testing.T) {

	directory := t.TempDir()

	config := ParseConfig([]string{
		"--playground=" + directory,
		"--sandbox=" + directory,
		"--model=huihui/model=tag",
	})

	if config == nil {
		t.Fatalf("Expected a config to be parsed")
	}

	if config.Model != "huihui/model=tag" {
		t.Errorf("Expected model %q, got %q", "huihui/model=tag", config.Model)
	}

}
