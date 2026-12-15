//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToChangelogGrid(element *dom.Element) *ChangelogGrid {

	component := components.NewComponent(element)

	return &ChangelogGrid{
		Component: &component,
		entries:   make([]*app_types.ChangelogEntry, 0),
	}

}
