//go:build wasm

package components

import std_html "html"

func renderSidebarSelect(label string, name string, value string, options [][2]string) string {

	html := "<label class=\"filter-field\"><span>" + std_html.EscapeString(label) + "</span><select data-filter=\"" + std_html.EscapeString(name) + "\">"

	for _, option := range options {

		if len(option) == 2 {

			selected := ""

			if option[0] == value {
				selected = " selected=\"\""
			}

			html += "<option value=\"" + std_html.EscapeString(option[0]) + "\"" + selected + ">" + std_html.EscapeString(option[1]) + "</option>"

		}

	}

	html += "</select></label>"

	return html

}
