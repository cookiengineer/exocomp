package html

import parser_markdown "exocomp/parsers/markdown"
import utils_text "exocomp/utils/text"
import std_html "html"
import "strings"

// RenderMarkdown parses markdown and renders safe HTML for a chat message.
func RenderMarkdown(raw string) string {

	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	normalized = utils_text.SanitizeText(normalized)
	document := parser_markdown.ParseFragment(normalized)
	rendered := RenderDocument(document)

	if rendered == "" && strings.TrimSpace(normalized) != "" {
		return "<p>" + std_html.EscapeString(strings.TrimSpace(normalized)) + "</p>"
	} else {
		return rendered
	}

}
