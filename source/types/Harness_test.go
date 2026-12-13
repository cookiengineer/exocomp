package types

import "slices"
import "testing"

func validTestHarness() *Harness {

	return &Harness{
		Name:        "coder",
		Description: "Go implementation tool surface",
		AllowedTools: []string{
			"agents.Quit",
			"files.Read",
		},
		AllowedPrograms: []string{
			"go",
			"gofmt",
		},
		AllowedImages: []string{
			"docker.io/library/golang:1.27",
		},
		RequiredCapabilities: []Capability{
			{Type: CapabilityNetworkConnect, Scope: "example.com"},
		},
		DefaultSandbox:     "./work/coder",
		TimeoutSeconds:     1800,
		IdleTimeoutSeconds: 300,
	}

}

func TestHarness_Validate(t *testing.T) {

	harness := validTestHarness()

	if err := harness.Validate(); err != nil {
		t.Errorf("Expected %v to be nil", err)
	}

	if harness.IsValid() == false {
		t.Errorf("Expected %v to be true", harness.IsValid())
	}

}

func TestHarness_Validate_RejectsInvalidProperties(t *testing.T) {

	tests := []struct {
		name   string
		mutate func(harness *Harness)
	}{
		{"empty name", func(harness *Harness) { harness.Name = "" }},
		{"invalid name", func(harness *Harness) { harness.Name = "Coder_1" }},
		{"empty description", func(harness *Harness) { harness.Description = "" }},
		{"empty tool", func(harness *Harness) { harness.AllowedTools = []string{"files.Read", ""} }},
		{"invalid tool", func(harness *Harness) { harness.AllowedTools = []string{"files.read"} }},
		{"duplicate tool", func(harness *Harness) { harness.AllowedTools = []string{"files.Read", "files.Read"} }},
		{"empty program", func(harness *Harness) { harness.AllowedPrograms = []string{"go", ""} }},
		{"duplicate program", func(harness *Harness) { harness.AllowedPrograms = []string{"go", "go"} }},
		{"program with whitespace", func(harness *Harness) { harness.AllowedPrograms = []string{"go test"} }},
		{"empty image", func(harness *Harness) { harness.AllowedImages = []string{""} }},
		{"empty capability type", func(harness *Harness) {
			harness.RequiredCapabilities = []Capability{{Type: "", Scope: "example.com"}}
		}},
		{"empty capability scope", func(harness *Harness) {
			harness.RequiredCapabilities = []Capability{{Type: CapabilityNetworkConnect, Scope: ""}}
		}},
		{"unknown capability type", func(harness *Harness) {
			harness.RequiredCapabilities = []Capability{{Type: "unknown.Type", Scope: "example.com"}}
		}},
		{"duplicate capability", func(harness *Harness) {
			harness.RequiredCapabilities = []Capability{
				{Type: CapabilityNetworkConnect, Scope: "example.com"},
				{Type: CapabilityNetworkConnect, Scope: "example.com"},
			}
		}},
		{"absolute sandbox", func(harness *Harness) { harness.DefaultSandbox = "/tmp/work" }},
		{"escaping sandbox", func(harness *Harness) { harness.DefaultSandbox = "../work" }},
		{"reserved sandbox", func(harness *Harness) { harness.DefaultSandbox = ".exocomp/work" }},
		{"negative timeout", func(harness *Harness) { harness.TimeoutSeconds = -1 }},
		{"negative idle timeout", func(harness *Harness) { harness.IdleTimeoutSeconds = -1 }},
	}

	for _, test := range tests {

		harness := validTestHarness()
		test.mutate(harness)

		if err := harness.Validate(); err == nil {
			t.Errorf("Expected %s to be invalid", test.name)
		}

	}

}

func TestHarness_Clone(t *testing.T) {

	harness := validTestHarness()
	clone := harness.Clone()

	if clone == harness {
		t.Fatalf("Expected a distinct harness")
	}

	clone.AllowedTools = append(clone.AllowedTools, "files.Write")
	clone.RequiredCapabilities = append(clone.RequiredCapabilities, Capability{Type: CapabilityFilesRead, Scope: "/tmp"})

	if slices.Equal(harness.AllowedTools, clone.AllowedTools) == true {
		t.Errorf("Expected allowed tools to be independent")
	}

	if len(harness.RequiredCapabilities) == len(clone.RequiredCapabilities) {
		t.Errorf("Expected capabilities to be independent")
	}

}

func TestParseHarness(t *testing.T) {

	data := []byte(`
name: recon
description: Read-only reconnaissance
allowed-tools:
  - agents.Quit
  - files.Read
allowed-programs:
  - httpx
default-sandbox: ./work/recon
`)

	harness, err := ParseHarness(data)

	if err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	if harness.Name != "recon" {
		t.Errorf("Expected harness name %q, got %q", "recon", harness.Name)
	}

	if harness.DefaultSandbox != "./work/recon" {
		t.Errorf("Expected default sandbox %q, got %q", "./work/recon", harness.DefaultSandbox)
	}

	if slices.Equal(harness.AllowedPrograms, []string{"httpx"}) == false {
		t.Errorf("Expected allowed programs to be parsed")
	}

}
