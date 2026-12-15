//go:build wasm

package controllers

import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/layout"
import "github.com/cookiengineer/gooey/components/ui"

func clearFooterErrors(footer *layout.Footer) {

	if footer == nil {
		return
	}

	label, ok := components.UnwrapComponent[*ui.Label](footer.Query("footer > label"))

	if ok == false || label == nil || label.Component.Element == nil {
		return
	}

	label.Label = ""
	label.Component.Element.SetInnerHTML("")

}
