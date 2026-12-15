//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToFactTable(element *dom.Element) *FactTable {

	component := components.NewComponent(element)

	return &FactTable{
		Component: &component,
		facts:     make([]*app_types.Fact, 0),
	}

}
