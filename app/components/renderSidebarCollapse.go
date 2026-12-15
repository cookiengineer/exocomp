//go:build wasm

package components

import std_html "html"

func renderSidebarCollapse(is_collapsed bool) string {

	state := "nested"
	label := "Collapse Packages"

	if is_collapsed == true {

		state = "collapsed"
		label = "Expand Packages"

	}

	return "<div class=\"filter-actions\"><button type=\"button\" data-action=\"toggle-collapse\" data-state=\"" + std_html.EscapeString(state) + "\">" + std_html.EscapeString(label) + "</button></div>"

}
