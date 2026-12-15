//go:build wasm

package controllers

import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/layout"
import "github.com/cookiengineer/gooey/components/ui"

// setFooterErrors writes validation errors into the mapped error label of a
// dialog footer. The label is part of the footer Component Graph, so it
// survives the dialog's reconciliation.
func setFooterErrors(footer *layout.Footer, errors []string) {

	if footer == nil {
		return
	}

	label, ok := components.UnwrapComponent[*ui.Label](footer.Query("footer > label"))

	if ok == false || label == nil || label.Component.Element == nil {
		return
	}

	html := ""

	for _, err := range errors {
		html += "<b>" + err + "</b>"
	}

	label.Label = html
	label.Component.Element.SetInnerHTML(html)

}
