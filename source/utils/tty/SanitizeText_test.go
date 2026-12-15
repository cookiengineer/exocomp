package tty

import "testing"

func TestSanitizeText_PreservesUnicodeAndDropsControls(t *testing.T) {

	input := "✅\x1b[31mred\x1b[0m\x07⚠️\u202e\n\t界"
	expected := "✅red⚠️\n\t界"
	result := SanitizeText(input)

	if result != expected {
		t.Errorf("Expected %q, got %q", expected, result)
	}

}

func TestSanitizeText_ReplacesInvalidUTF8(t *testing.T) {

	input := string([]byte{'a', 0xff, 'b'})
	result := SanitizeText(input)

	if result != "a\uFFFDb" {
		t.Errorf("Expected replacement rune, got %q", result)
	}

}
