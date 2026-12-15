//go:build wasm

package components

import std_html "html"
import "strings"

func renderSidebarSearch(label string, placeholder string, value string) string {

	if strings.TrimSpace(placeholder) == "" {
		placeholder = "Search ..."
	}

	return "<label class=\"filter-field\"><span>" + std_html.EscapeString(label) + "</span><input type=\"search\" data-filter=\"query\" value=\"" + std_html.EscapeString(value) + "\" placeholder=\"" + std_html.EscapeString(placeholder) + "\"/></label>"

}
