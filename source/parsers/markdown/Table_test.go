package markdown

import utils_tty "exocomp/utils/tty"
import "strings"
import "testing"

func TestParseTable_AlignsColumns(t *testing.T) {

	table := ParseTable("| Name | Value |\n|:-----|------:|\n| a | 12345 |\n| longer | 7 |")

	if table.Columns() != 2 {
		t.Fatalf("Expected 2 columns, got %d", table.Columns())
	}

	if len(table.Alignments) != 2 || table.Alignments[0] != "left" || table.Alignments[1] != "right" {
		t.Errorf("Expected left/right alignments, got %v", table.Alignments)
	}

	lines := strings.Split(strings.TrimSuffix(table.String(), "\n"), "\n")

	if len(lines) != 4 {
		t.Fatalf("Expected 4 table lines, got %d", len(lines))
	}

	for index, line := range lines {

		if utils_tty.StringWidth(line) != utils_tty.StringWidth(lines[0]) {
			t.Errorf("Expected line %d %q to match header width %q", index, line, lines[0])
		}

	}

}

func TestParseTable_HandlesOptionalOuterPipesAndRaggedRows(t *testing.T) {

	table := ParseTable("a | b\n--- | ---\n1\n2 | 3 | 4")

	if table.Columns() != 3 {
		t.Fatalf("Expected 3 columns, got %d", table.Columns())
	}

	if len(table.Rows) != 2 {
		t.Fatalf("Expected 2 rows, got %d", len(table.Rows))
	}

	if table.Rows[0][1] != "" || table.Rows[0][2] != "" {
		t.Errorf("Expected missing cells to be padded, got %v", table.Rows[0])
	}

	if table.Rows[1][2] != "4" {
		t.Errorf("Expected extra cell to be preserved, got %v", table.Rows[1])
	}

}

func TestParseTable_UsesDisplayWidth(t *testing.T) {

	table := ParseTable("| A | B |\n|---|---|\n| 界 | x |\n| abc | y |")
	lines := strings.Split(strings.TrimSuffix(table.String(), "\n"), "\n")

	if len(lines) < 4 {
		t.Fatalf("Expected table lines, got %d", len(lines))
	}

	target := strings.Index(lines[3], "y")
	header_target := strings.Index(lines[0], "B")

	if target != header_target {
		t.Errorf("Expected B and y at the same display column, got %d and %d", header_target, target)
	}

	if utils_tty.StringWidth(lines[0]) != utils_tty.StringWidth(lines[3]) {
		t.Errorf("Expected rows to have the same display width, got %q and %q", lines[0], lines[3])
	}

}

func TestParseTable_EscapesPipesInCells(t *testing.T) {

	table := ParseTable("| A | B |\n|---|---|\n| a \\| b | c |")

	if len(table.Rows) != 1 || table.Rows[0][0] != "a | b" {
		t.Fatalf("Expected escaped pipe in cell, got %v", table.Rows)
	}

	if strings.Contains(table.String(), "| a \\| b | c |") == false {
		t.Errorf("Expected escaped pipe to stay in cell, got %q", table.String())
	}

}

func TestParseTable_PreservesUnicodeStatusIndicators(t *testing.T) {

	table := ParseTable("| Status | Issue |\n|---|---|\n| ✅ | fixed |\n| ⚠️ | warning |\n| 🟢 | low |\n| 🔴 | critical |")

	lines := strings.Split(strings.TrimSuffix(table.String(), "\n"), "\n")

	if len(lines) != 6 {
		t.Fatalf("Expected 6 table lines, got %d", len(lines))
	}

	if strings.Contains(lines[2], "â") == true || strings.Contains(lines[2], "✅") == false {
		t.Errorf("Expected checkmark to survive table parsing, got %q", lines[2])
	}

	if strings.Contains(lines[3], "⚠️") == false {
		t.Errorf("Expected warning emoji sequence to survive table parsing, got %q", lines[3])
	}

	for index, line := range lines {

		if utils_tty.StringWidth(line) != utils_tty.StringWidth(lines[0]) {
			t.Errorf("Expected line %d %q to match header width %q", index, line, lines[0])
		}

	}

}

func TestParseTable_AllowsEmojiInCells(t *testing.T) {

	table := ParseTable("| A | B |\n|---|---|\n| 👨‍💻 | 🇺🇸 |\n| 1️⃣ | 🟩 |")

	if table.Rows[0][0] != "👨‍💻" || table.Rows[0][1] != "🇺🇸" {
		t.Errorf("Expected ZWJ and flag emoji to survive, got %v", table.Rows[0])
	}

	if table.Rows[1][0] != "1️⃣" || table.Rows[1][1] != "🟩" {
		t.Errorf("Expected keycap and square emoji to survive, got %v", table.Rows[1])
	}

}
