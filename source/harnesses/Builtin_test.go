package harnesses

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
