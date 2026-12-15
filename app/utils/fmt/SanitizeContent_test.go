package fmt

import "testing"

func TestSanitizeContent_StripsControlsAndEscapesHTML(t *testing.T) {

	input := "<span>\x1b[31mtext\x1b[0m\u202e</span>"
	expected := "&lt;span&gt;text&lt;/span&gt;"
	result := SanitizeContent(input)

	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}

}

func TestSanitizeContent_PreservesEmoji(t *testing.T) {

	input := "✅ 🔴 ⚠️ 👨‍💻"
	result := SanitizeContent(input)

	if result != input {
		t.Errorf("Expected emoji to be preserved, got %q", result)
	}

}
