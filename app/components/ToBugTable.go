//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToBugTable(element *dom.Element) *BugTable {

	component := components.NewComponent(element)

	return &BugTable{
		Component: &component,
		bugs:      make([]*app_types.Bug, 0),
	}

}
