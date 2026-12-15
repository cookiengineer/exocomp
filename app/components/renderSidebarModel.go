//go:build wasm

package components

import sidebar_model "exocomp/utils/chat/sidebar"
import std_html "html"
import "strings"

// renderSidebarModel produces the shared semantic markup used by both
// agent and activity sidebars. Layout and state styling live in CSS roles.
func renderSidebarModel(kind string, model sidebar_model.Model) string {

	html := "<nav aria-label=\"" + std_html.EscapeString(kind) + "\">"

	if model.Title != "" {
		html += "<div data-role=\"sidebar-title\">" + std_html.EscapeString(model.Title) + "</div>"
	}

	if len(model.Sections) == 0 {

		html += "<p data-role=\"sidebar-empty\">" + std_html.EscapeString(model.Empty) + "</p>"

	} else {

		for _, section := range model.Sections {

			html += "<sidebar-section data-role=\"sidebar-section\">"

			if section.Heading != "" {
				html += "<h4 data-role=\"sidebar-heading\">" + std_html.EscapeString(section.Heading) + "</h4>"
			}

			for _, entry := range section.Entries {

				attributes := "data-tone=\"" + std_html.EscapeString(string(entry.Tone)) + "\""

				if entry.Selected == true {
					attributes += " data-selected=\"true\" aria-current=\"true\""
				}

				if entry.Status != "" {
					attributes += " data-status=\"" + std_html.EscapeString(entry.Status) + "\""
				}

				detail := ""

				if entry.Detail != "" {
					detail = "<span data-role=\"sidebar-detail\">" + std_html.EscapeString(entry.Detail) + "</span>"
				}

				html += "<button type=\"button\" data-role=\"sidebar-item\" data-id=\"" + std_html.EscapeString(entry.ID) + "\" " + attributes + ">"
				html += "<span data-role=\"sidebar-item-title\">" + std_html.EscapeString(entry.Title) + "</span>"
				if detail != "" {
					html += " " + detail
				}
				html += "</button>"

			}

			html += "</sidebar-section>"

		}

	}

	html += "</nav>"

	return strings.TrimSpace(html)

}
