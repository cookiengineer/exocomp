package harnesses

import "slices"
import "testing"

func TestHarnesses_ContainsExpectedHarnesses(t *testing.T) {

	expected := []string{
		"architect",
		"coder",
		"exploiter",
		"pentest-lead",
		"reproducer",
		"reverser",
		"software-lead",
		"summarizer",
		"tester",
		"threathunter",
		"webresearcher",
		"webscanner",
	}

	for _, name := range expected {

		harness := Builtin(name)

		if harness == nil {
			t.Errorf("Expected harness %q to be present", name)
		} else if harness.Validate() != nil {
			t.Errorf("Expected harness %q to be valid", name)
		}

	}

}

func TestHarnesses_CoordinatorsReadSamples(t *testing.T) {

	for _, role := range []string{"pentest-lead", "software-lead"} {

		harness := Builtin(role)

		if harness == nil {
			t.Fatalf("Expected harness %q to be present", role)
		}

		for _, method := range []string{"samples.List", "samples.Get", "samples.Search", "samples.GetAnalysis", "samples.ListArtifacts"} {

			if slices.Contains(harness.AllowedTools, method) == false {
				t.Errorf("Expected harness %q to allow %q", role, method)
			}

		}

		for _, method := range []string{"samples.Register", "samples.UpdateSample", "samples.Export", "samples.Inspect"} {

			if slices.Contains(harness.AllowedTools, method) == true {
				t.Errorf("Expected harness %q not to allow %q", role, method)
			}

		}

	}

}
