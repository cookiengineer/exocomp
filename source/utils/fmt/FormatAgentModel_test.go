package fmt

import "testing"

func TestFormatAgentModel_PreservesCommonModelNames(t *testing.T) {

	models := []string{
		"deepseek-v4-pro:cloud",
		"huihui_ai/Qwen3.8-abliterated:27b",
		"meta-llama/Llama-3.1-70B-Instruct",
		"gpt-4o",
	}

	for _, model := range models {

		result := FormatAgentModel(model)

		if result != model {
			t.Errorf("Expected %q to be %q", result, model)
		}

	}

}

func TestFormatAgentModel_TrimsAndDropsInvalidCharacters(t *testing.T) {

	result := FormatAgentModel("  model with spaces  ")

	if result != "modelwithspaces" {
		t.Errorf("Expected %q, got %q", "modelwithspaces", result)
	}

}
