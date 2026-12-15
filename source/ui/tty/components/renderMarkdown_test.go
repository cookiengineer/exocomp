package components

import "exocomp/ui/tty/colors"
import utils_tty "exocomp/utils/tty"
import "strings"
import "testing"

func markdownText(line transcriptLine) string {

	builder := strings.Builder{}

	for _, span := range line.Spans {
		builder.WriteString(span.Text)
	}

	return builder.String()

}

func TestRenderMarkdownHeadingAndList(t *testing.T) {

	lines := renderMarkdown("# Heading\n\n- first item\n- second item", 60)

	found_heading := false
	found_list := false

	for _, line := range lines {

		text := markdownText(line)

		if text == "Heading" {

			found_heading = true

			if len(line.Spans) == 0 || line.Spans[0].Style.Attributes&utils_tty.AttrBold == 0 {
				t.Errorf("Expected bold heading style")
			}

		}

		if strings.Contains(text, "• first item") {
			found_list = true
		}

	}

	if found_heading == false {
		t.Errorf("Expected a heading line")
	}

	if found_list == false {
		t.Errorf("Expected a list item line")
	}

}

func TestRenderMarkdownCodeAndBold(t *testing.T) {

	lines := renderMarkdown("```go\nfmt.Println(\"x\")\n```\n\nThis is **bold** and `code`.", 60)

	found_code := false
	found_bold := false
	found_inline := false

	for _, line := range lines {

		text := markdownText(line)

		if strings.Contains(text, "fmt.Println") {

			found_code = true

			if line.HasFill == false {
				t.Errorf("Expected code block fill")
			}

		}

		for _, span := range line.Spans {

			if span.Text == "bold" && span.Style.Attributes&utils_tty.AttrBold != 0 {
				found_bold = true
			}

			if span.Text == "code" && span.Style.Foreground == colors.MarkdownCode {
				found_inline = true
			}

		}

	}

	if found_code == false {
		t.Errorf("Expected a code block line")
	}

	if found_bold == false {
		t.Errorf("Expected bold inline text")
	}

	if found_inline == false {
		t.Errorf("Expected inline code style")
	}

}

func TestRenderMarkdownPreservesBlankLines(t *testing.T) {

	lines := renderMarkdown("First\n\n\nSecond", 40)
	blanks := 0

	for _, line := range lines {
		if len(line.Spans) == 0 && line.HasFill == false {
			blanks++
		}
	}

	if blanks == 2 {
		// Expected two preserved blank lines.
	} else {
		t.Errorf("Expected 2 blank lines, got %d", blanks)
	}

}

func TestRenderMarkdownBlockquoteAndH6(t *testing.T) {

	lines := renderMarkdown("###### Heading\n\n> quoted\n\n---", 40)

	found_heading := false
	found_quote := false
	found_rule := false

	for _, line := range lines {

		text := markdownText(line)

		if text == "Heading" {
			found_heading = true
		}

		if strings.Contains(text, "│ quoted") {
			found_quote = true
		}

		if strings.Contains(text, "────") {
			found_rule = true
		}

	}

	if found_heading == false {
		t.Errorf("Expected h6 heading")
	}

	if found_quote == false {
		t.Errorf("Expected blockquote")
	}

	if found_rule == false {
		t.Errorf("Expected horizontal rule")
	}

}

func TestRenderMarkdownLink(t *testing.T) {

	lines := renderMarkdown("[example](https://example.com/)", 60)
	found_label := false
	found_url := false

	for _, line := range lines {
		text := markdownText(line)
		if strings.Contains(text, "example") {
			found_label = true
		}
		if strings.Contains(text, "https://example.com/") {
			found_url = true
		}
	}

	if found_label == false || found_url == false {
		t.Errorf("Expected link label and URL, got %q", markdownText(lines[0]))
	}

}

func TestRenderMarkdownBlankLinesAroundHeading(t *testing.T) {

	lines := renderMarkdown("foobar\n## test\nfoobar", 60)
	expected := []string{"foobar", "", "test", "", "foobar"}

	if len(lines) != len(expected) {
		t.Fatalf("Expected %d lines, got %d", len(expected), len(lines))
	}

	for index, text := range expected {
		if markdownText(lines[index]) != text {
			t.Errorf("Expected line %d to be %q, got %q", index, text, markdownText(lines[index]))
		}
	}

}

func TestRenderMarkdownHeadingAtStart(t *testing.T) {

	lines := renderMarkdown("## test\nfoobar", 60)
	expected := []string{"test", "", "foobar"}

	if len(lines) != len(expected) {
		t.Fatalf("Expected %d lines, got %d", len(expected), len(lines))
	}

	for index, text := range expected {
		if markdownText(lines[index]) != text {
			t.Errorf("Expected line %d to be %q, got %q", index, text, markdownText(lines[index]))
		}
	}

}

func TestRenderMarkdownHeadingDoesNotDuplicateBlankLines(t *testing.T) {

	lines := renderMarkdown("foobar\n\n## test\n\nfoobar", 60)
	expected := []string{"foobar", "", "test", "", "foobar"}

	if len(lines) != len(expected) {
		t.Fatalf("Expected %d lines, got %d", len(expected), len(lines))
	}

	for index, text := range expected {
		if markdownText(lines[index]) != text {
			t.Errorf("Expected line %d to be %q, got %q", index, text, markdownText(lines[index]))
		}
	}

}

func TestRenderMarkdownConsecutiveHeadings(t *testing.T) {

	lines := renderMarkdown("## one\n## two", 60)
	expected := []string{"one", "", "two"}

	if len(lines) != len(expected) {
		t.Fatalf("Expected %d lines, got %d", len(expected), len(lines))
	}

	for index, text := range expected {
		if markdownText(lines[index]) != text {
			t.Errorf("Expected line %d to be %q, got %q", index, text, markdownText(lines[index]))
		}
	}

}

func TestRenderMarkdownLineBreak(t *testing.T) {

	lines := renderMarkdown("First\nSecond", 40)

	if len(lines) < 2 {
		t.Fatalf("Expected two lines, got %d", len(lines))
	}

	if markdownText(lines[0]) != "First" || markdownText(lines[1]) != "Second" {
		t.Errorf("Expected First and Second, got %q and %q", markdownText(lines[0]), markdownText(lines[1]))
	}

}

func TestRenderMarkdown_TableAlignment(t *testing.T) {

	lines := renderMarkdown("| Name | Value |\n|:-----|------:|\n| a | 100 |\n| longer | 2 |\n\nAfter", 60)
	table_lines := make([]string, 0)

	for _, line := range lines {

		text := markdownText(line)

		if strings.HasPrefix(text, "|") == true {
			table_lines = append(table_lines, text)
		}

	}

	if len(table_lines) != 4 {
		t.Fatalf("Expected 4 rendered table lines, got %d: %v", len(table_lines), table_lines)
	}

	width := utils_tty.StringWidth(table_lines[0])

	for index, line := range table_lines {

		if utils_tty.StringWidth(line) != width {
			t.Errorf("Expected table line %d to match width %d, got %q (%d)", index, width, line, utils_tty.StringWidth(line))
		}

	}

	if strings.Contains(table_lines[3], "| longer |     2 |") == false {
		t.Errorf("Expected right-aligned numeric cell, got %q", table_lines[3])
	}

	found_after := false

	for _, line := range lines {

		if strings.TrimSpace(markdownText(line)) == "After" {
			found_after = true
		}

	}

	if found_after == false {
		t.Errorf("Expected content after table")
	}

}

func TestRenderMarkdown_TableFitsWidth(t *testing.T) {

	lines := renderMarkdown("| Name | Description | Value |\n|------|-------------|-------|\n| alpha | a very long description that does not fit | 123456 |", 30)

	for _, line := range lines {

		text := markdownText(line)

		if strings.HasPrefix(text, "|") == true && utils_tty.StringWidth(text) > 30 {
			t.Errorf("Expected table line %q to fit width 30, got %d", text, utils_tty.StringWidth(text))
		}

	}

}

func TestRenderMarkdown_TableWideRunes(t *testing.T) {

	lines := renderMarkdown("| A | B |\n|---|---|\n| 界 | x |", 40)
	table_lines := make([]string, 0)

	for _, line := range lines {

		text := markdownText(line)

		if strings.HasPrefix(text, "|") == true {
			table_lines = append(table_lines, text)
		}

	}

	if len(table_lines) != 3 {
		t.Fatalf("Expected 3 table lines, got %d", len(table_lines))
	}

	if utils_tty.StringWidth(table_lines[0]) != utils_tty.StringWidth(table_lines[2]) {
		t.Errorf("Expected wide rune table rows to share width, got %q and %q", table_lines[0], table_lines[2])
	}

}

func TestRenderMarkdown_TablePreservesEmoji(t *testing.T) {

	lines := renderMarkdown("| Status | Item |\n|---|---|\n| ✅ | fixed |\n| 🔴 | critical |", 40)
	found_check := false
	found_red := false

	for _, line := range lines {

		text := markdownText(line)

		if strings.Contains(text, "✅") == true {
			found_check = true
		}

		if strings.Contains(text, "🔴") == true {
			found_red = true
		}

		if strings.Contains(text, "â") == true {
			t.Errorf("Expected no mojibake in table line, got %q", text)
		}

	}

	if found_check == false || found_red == false {
		t.Errorf("Expected status emoji in rendered table, got check=%v red=%v", found_check, found_red)
	}

}
