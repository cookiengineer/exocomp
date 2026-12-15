//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToChangelogTable(element *dom.Element) *ChangelogTable {

	component := components.NewComponent(element)

	return &ChangelogTable{
		Component: &component,
		entries:   make([]*app_types.ChangelogEntry, 0),
	}

}
