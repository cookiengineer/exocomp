package tty

import "testing"

func TestGraphemes_KeepsEmojiSequencesTogether(t *testing.T) {

	clusters := Graphemes("👨‍💻✅⚠️🇺🇸1️⃣")

	if len(clusters) != 5 {
		t.Fatalf("Expected 5 grapheme clusters, got %d: %v", len(clusters), clusters)
	}

	for index, cluster := range clusters {

		if StringWidth(cluster) != 2 {
			t.Errorf("Expected cluster %d %q to have width 2, got %d", index, cluster, StringWidth(cluster))
		}

	}

}

func TestTruncate_DoesNotSplitEmoji(t *testing.T) {

	if Truncate("a✅b", 2) != "a" {
		t.Errorf("Expected truncation to stop before emoji, got %q", Truncate("a✅b", 2))
	}

	if Truncate("✅✅", 2) != "✅" {
		t.Errorf("Expected one whole emoji, got %q", Truncate("✅✅", 2))
	}

}
