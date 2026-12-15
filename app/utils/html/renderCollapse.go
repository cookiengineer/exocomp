package html

import utils_text "exocomp/utils/text"
import std_html "html"

func renderCollapse(kind string, label string, preview string, body string) string {

	summary := "<summary><span class=\"type\">" + std_html.EscapeString(utils_text.SanitizeText(label)) + "</span>"

	if preview != "" {
		summary += "<span class=\"preview\">" + std_html.EscapeString(utils_text.SanitizeText(preview)) + "</span>"
	}

	summary += "</summary>"

	return "<details class=\"message-collapse " + kind + "\">" + summary + body + "</details>"

}
