//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToBugGrid(element *dom.Element) *BugGrid {

	component := components.NewComponent(element)

	return &BugGrid{
		Component: &component,
		bugs:      make([]*app_types.Bug, 0),
	}

}
