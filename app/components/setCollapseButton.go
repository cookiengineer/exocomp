//go:build wasm

package components

import "github.com/cookiengineer/gooey/bindings/dom"

func setCollapseButton(element *dom.Element, is_collapsed bool) {

	if element == nil {
		return
	}

	button := element.QuerySelector("button[data-action=\"toggle-collapse\"]")

	if button == nil {
		return
	}

	if is_collapsed == true {

		button.SetAttribute("data-state", "collapsed")
		button.SetTextContent("Expand Packages")

	} else {

		button.SetAttribute("data-state", "nested")
		button.SetTextContent("Collapse Packages")

	}

}
