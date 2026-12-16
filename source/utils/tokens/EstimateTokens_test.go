package tokens

import "testing"

func TestEstimateTokens(t *testing.T) {

	if result := EstimateTokens(""); result != 0 {
		t.Errorf("Expected 0 tokens for empty text, got %d", result)
	}

	if result := EstimateTokens("abcd"); result != 1 {
		t.Errorf("Expected 1 token, got %d", result)
	}

	if result := EstimateTokens("abcdefgh"); result != 2 {
		t.Errorf("Expected 2 tokens, got %d", result)
	}

}
